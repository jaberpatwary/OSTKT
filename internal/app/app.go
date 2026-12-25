package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ticket-system/internal/adapter/email"
	"ticket-system/internal/adapter/excel"
	"ticket-system/internal/adapter/filesystem"
	"ticket-system/internal/adapter/httpapi"
	"ticket-system/internal/adapter/mailbox"
	"ticket-system/internal/adapter/postgres"
	"ticket-system/internal/config"
	"ticket-system/internal/usecase"
)

func Run(cfg config.Config) error {
	location, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		log.Printf("could not load timezone %q; using UTC: %v", cfg.Timezone, err)
		location = time.UTC
	}

	employees, err := excel.NewEmployeeStore(cfg.ExcelPath, cfg.ExcelSheet, cfg.IncludeInactive)
	if err != nil {
		return fmt.Errorf("load employee workbook %q: %w", cfg.ExcelPath, err)
	}

	db, err := postgres.Open(cfg)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get database connection pool: %w", err)
	}
	defer sqlDB.Close()

	ticketRepository := postgres.NewTicketRepository(db)
	if err := ticketRepository.Migrate(); err != nil {
		return fmt.Errorf("migrate ticket schema: %w", err)
	}
	taskRepository := postgres.NewTaskRepository(db)
	if err := taskRepository.Migrate(); err != nil {
		return fmt.Errorf("migrate task schema: %w", err)
	}
	securityRepository := postgres.NewSecurityRepository(db)
	if err := securityRepository.Migrate(); err != nil {
		return fmt.Errorf("migrate security schema: %w", err)
	}
	rateLimitRepository := postgres.NewRateLimitRepository(db)
	if err := rateLimitRepository.Migrate(); err != nil {
		return fmt.Errorf("migrate rate limit schema: %w", err)
	}
	notificationRepository := postgres.NewNotificationRepository(db)
	if err := notificationRepository.Migrate(); err != nil {
		return fmt.Errorf("migrate notification schema: %w", err)
	}
	activityRepository := postgres.NewWorkActivityRepository(db)
	if err := activityRepository.Migrate(); err != nil {
		return fmt.Errorf("migrate work activity schema: %w", err)
	}
	attachmentRepository := postgres.NewAttachmentRepository(db)
	if err := attachmentRepository.Migrate(); err != nil {
		return fmt.Errorf("migrate attachment schema: %w", err)
	}
	platformRepository := postgres.NewPlatformRepository(db)
	if err := platformRepository.Migrate(); err != nil {
		return fmt.Errorf("migrate operations workspace schema: %w", err)
	}
	attachmentStorage, err := filesystem.NewAttachmentStorage(cfg.AttachmentDir)
	if err != nil {
		return fmt.Errorf("initialize attachment storage: %w", err)
	}
	securityService := usecase.NewSecurityService(securityRepository, cfg.MFAEncryptionKey)
	if cfg.Environment == "production" {
		securityService.RequireProductionPasswordPolicy()
	}
	if err := securityService.BootstrapAdmin(context.Background(), cfg.AppUser, cfg.AppPassword); err != nil {
		return fmt.Errorf("bootstrap administrator account: %w", err)
	}
	if cfg.Environment == "production" {
		if err := securityService.ValidateProductionPasswords(context.Background()); err != nil {
			return fmt.Errorf("validate production account passwords: %w", err)
		}
	}

	mailer := email.NewSender(cfg)
	if mailer.Enabled() {
		log.Printf("SMTP enabled: %s:%d (from: %s)", cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPFrom)
	} else {
		log.Println("SMTP is not configured; completed tickets will be saved without email")
	}

	ticketService := usecase.NewTicketService(ticketRepository, employees, mailer, location)
	ticketService.SetBusinessCalendar(usecase.NewBusinessCalendar(cfg.SLABusinessHours, location, cfg.SLABusinessStart, cfg.SLABusinessEnd, cfg.SLABusinessDays, cfg.SLAHolidays))
	taskService := usecase.NewTaskService(taskRepository)
	notificationService := usecase.NewNotificationService(ticketService, taskService, securityService, notificationRepository, location)
	activityService := usecase.NewWorkActivityService(activityRepository)
	attachmentService := usecase.NewAttachmentService(attachmentRepository, attachmentStorage)
	platformService := usecase.NewPlatformService(platformRepository, location)
	mailInbox := mailbox.New(cfg, taskService, securityService, activityService, notificationService, log.Default())
	healthCheck := func(ctx context.Context) error {
		return sqlDB.PingContext(ctx)
	}
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpapi.NewRouterWithRateLimiter(ticketService, healthCheck, cfg, taskService, securityService, notificationService, activityService, attachmentService, platformService, rateLimitRepository),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       90 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	notificationDone := make(chan struct{})
	go func() {
		defer close(notificationDone)
		notificationService.Run(ctx, 5*time.Minute)
	}()
	mailInboxDone := make(chan struct{})
	if mailInbox.Enabled() {
		go func() {
			defer close(mailInboxDone)
			mailInbox.Run(ctx)
		}()
	} else {
		close(mailInboxDone)
	}
	defer func() {
		stop()
		<-notificationDone
		<-mailInboxDone
	}()
	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("HTTP server listening on http://localhost:%s", cfg.Port)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve HTTP: %w", err)
		}
	case <-ctx.Done():
		log.Println("shutting down HTTP server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("HTTP shutdown error: %v", err)
		}
		ticketService.WaitForEmails(shutdownCtx)
		cancel()
	}
	return nil
}

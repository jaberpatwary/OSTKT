package httpapi

import (
	"context"
	"github.com/gin-gonic/gin"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"ticket-system/internal/adapter/email"
	groqapi "ticket-system/internal/adapter/groq"
	"ticket-system/internal/config"
	"ticket-system/internal/domain"
	"ticket-system/internal/usecase"
	"time"
)

type TicketUseCase interface {
	SearchEmployees(query string, limit int) []domain.Employee
	ListEmployees() []domain.Employee
	EmployeeDirectoryStatus() domain.EmployeeDirectoryStatus
	Create(ctx context.Context, input usecase.CreateTicketInput) (domain.Ticket, bool, error)
	Complete(ctx context.Context, key string) (usecase.CompleteTicketResult, error)
	SetStatus(ctx context.Context, key, status string) (domain.Ticket, bool, error)
	Assign(ctx context.Context, key, assignee string) (domain.Ticket, error)
	SetPriority(ctx context.Context, key, priority string) (domain.Ticket, error)
	SetSLAPaused(ctx context.Context, key string, paused bool) (domain.Ticket, error)
	Get(ctx context.Context, key string) (domain.Ticket, error)
	List(ctx context.Context, status string, from, until time.Time, limit int) ([]domain.Ticket, int64, error)
	Page(ctx context.Context, status string, from, until time.Time, query string, limit, offset int) ([]domain.Ticket, int64, error)
}

type TaskUseCase interface {
	Create(ctx context.Context, input usecase.CreateTaskInput) (domain.Task, error)
	List(ctx context.Context, filter domain.TaskFilter) ([]domain.Task, int64, error)
	Update(ctx context.Context, id uint, input usecase.UpdateTaskInput) (domain.Task, error)
}

type SecurityUseCase interface {
	Authenticate(ctx context.Context, username, password string) (domain.User, error)
	CreateSession(ctx context.Context, username, password, otp string) (domain.SessionCredentials, error)
	AuthenticateSession(ctx context.Context, token, csrf string) (domain.User, error)
	RevokeSession(ctx context.Context, token string) error
	MFAStatus(ctx context.Context, userID uint) (bool, error)
	BeginMFASetup(ctx context.Context, user domain.User) (string, string, error)
	ConfirmMFASetup(ctx context.Context, user domain.User, code string) error
	DisableMFA(ctx context.Context, user domain.User, password, code string) error
	ChangePassword(ctx context.Context, user domain.User, currentPassword, newPassword string) error
	RequestPasswordReset(ctx context.Context, identity string) (email, token string, expiresAt time.Time, err error)
	CompletePasswordReset(ctx context.Context, token, newPassword string) error
	CompletePasswordResetWithUser(ctx context.Context, token, newPassword string) (domain.User, error)
	ListUsers(ctx context.Context) ([]domain.User, error)
	CreateUser(ctx context.Context, input domain.UserInput) (domain.User, error)
	UpdateUser(ctx context.Context, id uint, input domain.UserUpdate) (domain.User, error)
	RecordAudit(ctx context.Context, event domain.AuditEvent) error
	ListAudit(ctx context.Context, limit int) ([]domain.AuditEvent, error)
	ListPasswordChanges(ctx context.Context, limit int) ([]domain.AuditEvent, error)
}

type PasswordResetMailer interface {
	Enabled() bool
	SendPasswordReset(ctx context.Context, recipient, resetURL string, expiresAt time.Time) error
}

type NotificationUseCase interface {
	List(ctx context.Context, userID uint, unreadOnly bool, limit int) ([]domain.Notification, int64, error)
	MarkRead(ctx context.Context, userID, notificationID uint) (bool, error)
	MarkAllRead(ctx context.Context, userID uint) error
	ConfirmLaptopIssueReceipt(ctx context.Context, userID, issueID uint, receiverName, note string) (bool, error)
}

type TaskEventNotifier interface {
	NotifyTaskEvent(ctx context.Context, task domain.Task, event, detail string) error
}

type TicketEventNotifier interface {
	NotifyTicketEvent(ctx context.Context, ticket domain.Ticket, event, detail string) error
}

type InventoryIssueNotifier interface {
	NotifyLaptopIssueAcceptance(ctx context.Context, issue domain.InventoryIssue) error
}

type ActivityUseCase interface {
	Record(ctx context.Context, actor domain.User, workType string, workID uint, kind, message string) (domain.WorkActivity, error)
	List(ctx context.Context, workType string, workID uint, limit int) ([]domain.WorkActivity, error)
}

type AttachmentUseCase interface {
	Upload(ctx context.Context, actor domain.User, workType string, workID uint, filename string, source io.Reader) (domain.Attachment, error)
	List(ctx context.Context, workType string, workID uint) ([]domain.Attachment, error)
	Download(ctx context.Context, workType string, workID, attachmentID uint) (domain.Attachment, io.ReadCloser, error)
}

type PlatformUseCase interface {
	Services(ctx context.Context, includeInactive bool) ([]domain.ServiceCatalogItem, error)
	SaveService(ctx context.Context, item domain.ServiceCatalogItem) (domain.ServiceCatalogItem, error)
	Articles(ctx context.Context, search string, canSeeDrafts bool) ([]domain.KnowledgeArticle, error)
	SaveArticle(ctx context.Context, item domain.KnowledgeArticle) (domain.KnowledgeArticle, error)
	Assets(ctx context.Context, search string) ([]domain.Asset, error)
	SaveAsset(ctx context.Context, item domain.Asset) (domain.Asset, error)
	InventorySummary(ctx context.Context) (domain.InventorySummary, error)
	InventoryOverview(ctx context.Context, search, category string) (domain.InventoryOverview, error)
	InventoryMovementHistory(ctx context.Context, query, category, movementType, fromDate, toDate string, limit, offset int) (domain.InventoryMovementPage, error)
	CreateInventoryItem(ctx context.Context, item domain.InventoryItem, actor string) (domain.InventoryItem, error)
	UpdateInventoryItem(ctx context.Context, item domain.InventoryItem, actor string) (domain.InventoryItem, error)
	ArchiveInventoryItem(ctx context.Context, itemID uint, actor string) (domain.InventoryItem, error)
	AddInventoryStock(ctx context.Context, itemID uint, quantity int, actor, notes string) (domain.InventoryItem, error)
	IssueInventory(ctx context.Context, issue domain.InventoryIssue, actor string) (domain.InventoryIssue, error)
	RegisterAndIssueLaptop(ctx context.Context, item domain.InventoryItem, issue domain.InventoryIssue, actor string) (domain.InventoryIssue, error)
	TransferInventory(ctx context.Context, issueID uint, recipient domain.InventoryIssue, actor string) (domain.InventoryIssue, error)
	ReturnInventory(ctx context.Context, issueID uint, quantity int, actor, notes string) (domain.InventoryIssue, error)
	Changes(ctx context.Context, status string) ([]domain.ChangeRequest, error)
	SaveChange(ctx context.Context, item domain.ChangeRequest, creating bool) (domain.ChangeRequest, error)
	SetChangeStatus(ctx context.Context, id uint, status string) (domain.ChangeRequest, error)
	Incidents(ctx context.Context, recordType, status string) ([]domain.IncidentRecord, error)
	SaveIncident(ctx context.Context, item domain.IncidentRecord, creating bool) (domain.IncidentRecord, error)
	SetIncidentStatus(ctx context.Context, id uint, status string) (domain.IncidentRecord, error)
	ClaimInboundEmail(ctx context.Context, messageID string) (bool, error)
	InboundEmailStatus(ctx context.Context, messageID string) (string, bool, error)
	CompleteInboundEmail(ctx context.Context, messageID, ticketNumber string) error
	ReleaseInboundEmail(ctx context.Context, messageID string) error
}

type RateLimitUseCase interface {
	Allow(ctx context.Context, key string, maximum int, window time.Duration, now time.Time) (bool, error)
	Clear(ctx context.Context, key string) error
}

type ticketView struct {
	ID           uint            `json:"id"`
	TicketNumber string          `json:"ticket_number"`
	Employee     domain.Employee `json:"employee"`
	Problem      string          `json:"problem"`
	AssetTag     string          `json:"asset_tag"`
	CreatedBy    string          `json:"created_by"`
	AssignedTo   string          `json:"assigned_to"`
	Priority     string          `json:"priority"`
	SLADueAt     time.Time       `json:"sla_due_at"`
	SLAPaused    bool            `json:"sla_paused"`
	Status       string          `json:"status"`
	EmailQueued  bool            `json:"email_queued"`
	EmailSentAt  *time.Time      `json:"email_sent_at"`
	CreatedAt    time.Time       `json:"created_at"`
}

type taskView struct {
	ID          uint      `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	CreatedBy   string    `json:"created_by"`
	AssignedTo  string    `json:"assigned_to"`
	Priority    string    `json:"priority"`
	DueDate     string    `json:"due_date"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func toTaskView(task domain.Task) taskView {
	createdBy := strings.TrimSpace(task.CreatedBy)
	if createdBy == "" {
		createdBy = usecase.DefaultTaskCreator
	}
	assignedTo := strings.TrimSpace(task.AssignedTo)
	if assignedTo == "" {
		assignedTo = usecase.DefaultTaskAssignee
	}
	return taskView{ID: task.ID, Title: task.Title, Description: task.Description, CreatedBy: createdBy, AssignedTo: assignedTo, Priority: task.Priority, DueDate: task.DueDate, Status: task.Status, CreatedAt: task.CreatedAt, UpdatedAt: task.UpdatedAt}
}

func toView(ticket domain.Ticket, emailQueued bool) ticketView {
	return ticketView{
		ID: ticket.ID, TicketNumber: ticket.TicketNumber, Employee: ticket.Employee(),
		Status: ticket.Status, Problem: ticket.Problem, AssetTag: ticket.AssetTag, CreatedBy: ticket.CreatedBy, AssignedTo: ticket.AssignedTo,
		Priority: ticket.Priority, SLADueAt: ticket.SLADueAt, SLAPaused: ticket.SLAPausedAt != nil,
		EmailQueued: emailQueued, EmailSentAt: ticket.EmailSentAt,
		CreatedAt: ticket.CreatedAt,
	}
}

type Handler struct {
	tickets               TicketUseCase
	healthCheck           func(context.Context) error
	tasks                 TaskUseCase
	security              SecurityUseCase
	notifications         NotificationUseCase
	activities            ActivityUseCase
	attachments           AttachmentUseCase
	platform              PlatformUseCase
	rateLimiter           RateLimitUseCase
	backupDir             string
	backupInterval        time.Duration
	offsiteBackupRequired bool
	emailStatus           string
	emailRequired         bool
	emailWebhookSecret    string
	passwordResetMailer   PasswordResetMailer
	publicBaseURL         string
	sessionCookieSecure   bool
	loginMu               sync.Mutex
	loginFailures         map[string]loginRateEntry
	loginLastCleanup      time.Time
	assistant             *groqapi.Client
	assistantMu           sync.Mutex
	assistantRates        map[string]assistantRateEntry
	assistantLastCleanup  time.Time
}

type assistantRateEntry struct {
	window time.Time
	count  int
}

type loginRateEntry struct {
	window time.Time
	count  int
}

const maxRateLimitEntries = 4096
const rateLimitCleanupInterval = time.Minute

var assistantGluedAssign = regexp.MustCompile(`(?i)\bassing([[:alpha:]])`)
var assistantMisspelledAssign = regexp.MustCompile(`(?i)\bassing\b`)
var inboundTicketReference = regexp.MustCompile(`(?i)\bTKT-\d{6}\b`)

func normalizeAssistantBanglish(text string) string {
	text = assistantGluedAssign.ReplaceAllString(text, "assign $1")
	return assistantMisspelledAssign.ReplaceAllString(text, "assign")
}

func NewRouter(tickets TicketUseCase, healthCheck func(context.Context) error, cfg config.Config, taskServices ...TaskUseCase) *gin.Engine {
	var tasks TaskUseCase
	if len(taskServices) > 0 {
		tasks = taskServices[0]
	}
	return newRouter(tickets, healthCheck, cfg, tasks, nil, nil, nil, nil, nil)
}

func NewRouterWithSecurity(tickets TicketUseCase, healthCheck func(context.Context) error, cfg config.Config, tasks TaskUseCase, security SecurityUseCase) *gin.Engine {
	return newRouter(tickets, healthCheck, cfg, tasks, security, nil, nil, nil, nil)
}

func NewRouterWithOperations(tickets TicketUseCase, healthCheck func(context.Context) error, cfg config.Config, tasks TaskUseCase, security SecurityUseCase, notifications NotificationUseCase) *gin.Engine {
	return newRouter(tickets, healthCheck, cfg, tasks, security, notifications, nil, nil, nil)
}

func NewRouterWithActivity(tickets TicketUseCase, healthCheck func(context.Context) error, cfg config.Config, tasks TaskUseCase, security SecurityUseCase, notifications NotificationUseCase, activities ActivityUseCase) *gin.Engine {
	return newRouter(tickets, healthCheck, cfg, tasks, security, notifications, activities, nil, nil)
}

func NewRouterWithAttachments(tickets TicketUseCase, healthCheck func(context.Context) error, cfg config.Config, tasks TaskUseCase, security SecurityUseCase, notifications NotificationUseCase, activities ActivityUseCase, attachments AttachmentUseCase, platformServices ...PlatformUseCase) *gin.Engine {
	return newRouter(tickets, healthCheck, cfg, tasks, security, notifications, activities, attachments, nil, platformServices...)
}

func NewRouterWithRateLimiter(tickets TicketUseCase, healthCheck func(context.Context) error, cfg config.Config, tasks TaskUseCase, security SecurityUseCase, notifications NotificationUseCase, activities ActivityUseCase, attachments AttachmentUseCase, platform PlatformUseCase, rateLimiter RateLimitUseCase) *gin.Engine {
	return newRouter(tickets, healthCheck, cfg, tasks, security, notifications, activities, attachments, rateLimiter, platform)
}

func newRouter(tickets TicketUseCase, healthCheck func(context.Context) error, cfg config.Config, tasks TaskUseCase, security SecurityUseCase, notifications NotificationUseCase, activities ActivityUseCase, attachments AttachmentUseCase, rateLimiter RateLimitUseCase, platformServices ...PlatformUseCase) *gin.Engine {
	if cfg.GinMode != "" {
		gin.SetMode(cfg.GinMode)
	}
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.Use(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.Header("Cache-Control", "private, no-store, no-cache, must-revalidate, max-age=0")
			c.Header("Pragma", "no-cache")
		}
		c.Next()
	})
	var trustedProxies []string
	if strings.TrimSpace(cfg.TrustedProxies) != "" {
		for _, proxy := range strings.Split(cfg.TrustedProxies, ",") {
			if proxy = strings.TrimSpace(proxy); proxy != "" {
				trustedProxies = append(trustedProxies, proxy)
			}
		}
	}
	if err := router.SetTrustedProxies(trustedProxies); err != nil {
		log.Printf("invalid trusted proxy configuration; forwarded headers will be ignored: %v", err)
		_ = router.SetTrustedProxies(nil)
	}

	router.GET("/healthz", func(c *gin.Context) {
		if err := healthCheck(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"ok": false, "database": "unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true, "database": "connected"})
	})

	var platform PlatformUseCase
	if len(platformServices) > 0 {
		platform = platformServices[0]
	}
	emailStatus := "not_configured"
	mailSettings := []string{cfg.SMTPHost, cfg.SMTPUser, cfg.SMTPPassword, cfg.SMTPFrom}
	configuredMailSettings := 0
	for _, setting := range mailSettings {
		if strings.TrimSpace(setting) != "" {
			configuredMailSettings++
		}
	}
	if configuredMailSettings == len(mailSettings) {
		emailStatus = "configured"
	} else if configuredMailSettings > 0 {
		emailStatus = "incomplete"
	}
	handler := &Handler{tickets: tickets, healthCheck: healthCheck, tasks: tasks, security: security, notifications: notifications, activities: activities, attachments: attachments, platform: platform, rateLimiter: rateLimiter, backupDir: cfg.BackupDir, backupInterval: cfg.BackupInterval, offsiteBackupRequired: cfg.OffsiteBackupRequired, emailStatus: emailStatus, emailRequired: cfg.Environment == "production", emailWebhookSecret: cfg.EmailWebhookSecret, passwordResetMailer: email.NewSender(cfg), publicBaseURL: strings.TrimRight(cfg.AppBaseURL, "/"), sessionCookieSecure: cfg.SessionCookieSecure, assistant: groqapi.NewClient(cfg.GroqAPIKey, cfg.GroqModel), assistantRates: make(map[string]assistantRateEntry), loginFailures: make(map[string]loginRateEntry)}
	router.GET("/readyz", handler.readiness)
	router.POST("/integrations/email/inbound", handler.inboundEmail)
	site := router.Group("/")
	if security != nil {
		site.Use(handler.sessionAuthentication())
		site.GET("/login", func(c *gin.Context) {
			c.Header("Cache-Control", "no-store, no-cache, must-revalidate")
			c.File("./static/login.html")
		})
		site.GET("/password-reset", func(c *gin.Context) {
			c.Header("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
			c.Header("Referrer-Policy", "no-referrer")
			c.File("./static/password-reset.html")
		})
		site.POST("/api/auth/password-reset/request", handler.requestPasswordReset)
		site.POST("/api/auth/password-reset/complete", handler.completePasswordReset)
		site.GET("/account/security", func(c *gin.Context) { c.File("./static/account-security.html") })
		site.POST("/api/auth/login", handler.login)
		log.Println("Database-backed cookie session authentication enabled")
	} else if cfg.AppUser != "" && cfg.AppPassword != "" {
		site.Use(gin.BasicAuth(gin.Accounts{cfg.AppUser: cfg.AppPassword}))
		log.Println("🔒 Basic Auth enabled")
	}
	// Static UI assets must stay reachable before login so the login page can
	// load its local fonts and so protected pages can style the login redirect.
	router.StaticFile("/favicon.svg", "./static/favicon.svg")
	router.GET("/favicon.ico", func(c *gin.Context) { c.Redirect(http.StatusTemporaryRedirect, "/favicon.svg") })
	router.StaticFile("/theme.css", "./static/theme.css")
	router.StaticFile("/tailwind.generated.css", "./static/tailwind.generated.css")
	router.Static("/fonts", "./static/fonts")
	router.StaticFile("/premium.css", "./static/premium.css")
	router.StaticFile("/experience.css", "./static/experience.css")
	router.StaticFile("/workspace-design.css", "./static/workspace-design.css")
	router.StaticFile("/ui-refinements.css", "./static/ui-refinements.css")
	router.StaticFile("/premium-palette.css", "./static/premium-palette.css")
	router.StaticFile("/theme.js", "./static/theme.js")
	router.StaticFile("/notifications.js", "./static/notifications.js")
	router.StaticFile("/inventory.js", "./static/inventory.js")
	router.StaticFile("/work-activity.js", "./static/work-activity.js")
	router.StaticFile("/app-dashboard.js", "./static/app-dashboard.js")
	router.StaticFile("/ticket-admin.js", "./static/ticket-admin.js")
	router.StaticFile("/task-admin.js", "./static/task-admin.js")
	router.StaticFile("/team-directory.js", "./static/team-directory.js")
	router.StaticFile("/admin-enhancements.css", "./static/admin-enhancements.css")
	router.StaticFile("/admin-enhancements.js", "./static/admin-enhancements.js")
	site.Use(func(c *gin.Context) {
		path := c.Request.URL.Path
		if path == "/" || path == "/dashboard" || path == "/workspace" || path == "/inventory" || strings.HasPrefix(path, "/inventory/") || path == "/login" || path == "/password-reset" || path == "/account/security" || path == "/admin" || path == "/admin/tasks" || path == "/admin/inventory" || path == "/admin/users" || path == "/admin/audit" || path == "/admin/password-log" || path == "/admin/health" {
			c.Header("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
			c.Header("Pragma", "no-cache")
		}
		c.Next()
	})
	site.StaticFile("/", "./static/index.html")
	site.StaticFile("/dashboard", "./static/index.html")
	site.StaticFile("/workspace", "./static/operations.html")
	site.StaticFile("/inventory", "./static/operations.html")
	for _, path := range []string{"/inventory/overview", "/inventory/equipment", "/inventory/assignments", "/inventory/history", "/inventory/laptops", "/inventory/laptops/assign", "/inventory/laptops/permanent", "/inventory/laptops/temporary"} {
		site.StaticFile(path, "./static/operations.html")
	}
	site.StaticFile("/admin", "./static/admin.html")
	site.StaticFile("/admin/tasks", "./static/admin-tasks.html")
	if security != nil {
		site.GET("/admin/inventory", handler.requireRoles("admin", "manager"), func(c *gin.Context) { c.File("./static/operations.html") })
	} else {
		site.StaticFile("/admin/inventory", "./static/operations.html")
	}
	site.GET("/admin/users", handler.requireRoles("admin"), func(c *gin.Context) { c.File("./static/admin-users.html") })
	site.GET("/admin/audit", handler.requireRoles("admin", "manager"), func(c *gin.Context) { c.File("./static/admin-audit.html") })
	site.GET("/admin/password-log", handler.requireRoles("admin"), func(c *gin.Context) { c.File("./static/admin-password-log.html") })
	site.GET("/admin/health", handler.requireRoles("admin", "manager"), func(c *gin.Context) { c.File("./static/admin-health.html") })
	api := site.Group("/api")
	if security != nil {
		api.Use(handler.requireRoles("admin", "manager", "agent"))
		api.Use(handler.auditWrites())
		api.GET("/auth/me", handler.currentUser)
		api.POST("/auth/logout", handler.logout)
		api.POST("/auth/password", handler.changePassword)
		api.GET("/auth/mfa", handler.mfaStatus)
		api.POST("/auth/mfa/setup", handler.beginMFASetup)
		api.POST("/auth/mfa/confirm", handler.confirmMFASetup)
		api.POST("/auth/mfa/disable", handler.disableMFA)
		api.GET("/admin/users", handler.requireRoles("admin"), handler.listUsers)
		api.GET("/it-team", handler.listITTeam)
		api.POST("/admin/users", handler.requireRoles("admin"), handler.createUser)
		api.PUT("/admin/users/:id", handler.requireRoles("admin"), handler.updateUser)
		api.GET("/admin/audit", handler.requireRoles("admin", "manager"), handler.listAudit)
		api.GET("/admin/password-changes", handler.requireRoles("admin"), handler.listPasswordChanges)
		api.GET("/admin/operations/health", handler.requireRoles("admin", "manager"), handler.operationsHealth)
		if notifications != nil {
			api.GET("/notifications", handler.listNotifications)
			api.POST("/notifications/read-all", handler.markAllNotificationsRead)
			api.POST("/notifications/:id/read", handler.markNotificationRead)
			api.POST("/platform/inventory/issues/:id/receive", handler.confirmLaptopIssueReceipt)
		}
		if activities != nil {
			api.GET("/work/:type/:id/activity", handler.listWorkActivity)
			api.POST("/work/:type/:id/comments", handler.createWorkComment)
		}
		if attachments != nil {
			api.GET("/work/:type/:id/attachments", handler.listWorkAttachments)
			api.POST("/work/:type/:id/attachments", handler.uploadWorkAttachment)
			api.GET("/work/:type/:id/attachments/:attachmentID", handler.downloadWorkAttachment)
		}
	}
	if security == nil {
		api.GET("/auth/me", handler.currentUser)
		api.GET("/admin/operations/health", handler.operationsHealth)
	}
	api.GET("/search", handler.searchEmployees)
	api.GET("/assistant/status", handler.assistantStatus)
	api.POST("/assistant", handler.assistantChat)
	api.POST("/assistant/tasks", handler.assistantTaskChat)
	api.POST("/assistant/transcribe", handler.assistantTranscribe)
	api.GET("/tickets", handler.listTickets)
	api.GET("/tickets/export.csv", handler.exportTicketsCSV)
	api.POST("/tickets", handler.createTicket)
	api.GET("/tickets/:id", handler.getTicket)
	api.POST("/tickets/:id/done", handler.markDone)
	api.PATCH("/tickets/:id/status", handler.setTicketStatus)
	if security != nil {
		api.PUT("/tickets/:id/assignee", handler.requireRoles("admin", "manager"), handler.assignTicket)
	} else {
		api.PUT("/tickets/:id/assignee", handler.assignTicket)
	}
	api.PATCH("/tickets/:id/priority", handler.setTicketPriority)
	api.PATCH("/tickets/:id/sla", handler.setTicketSLAPause)
	api.GET("/tasks", handler.listTasks)
	api.GET("/tasks/export.csv", handler.exportTasksCSV)
	api.POST("/tasks", handler.createTask)
	api.PATCH("/tasks/:id", handler.updateTask)
	if platform != nil {
		api.GET("/platform/services", handler.listServices)
		api.GET("/platform/knowledge", handler.listKnowledge)
		api.GET("/platform/assets", handler.listAssets)
		api.GET("/platform/inventory/summary", handler.inventorySummary)
		api.GET("/platform/inventory", handler.inventoryOverview)
		api.GET("/platform/inventory/history", handler.inventoryMovementHistory)
		api.GET("/platform/inventory/history.csv", handler.exportInventoryMovementHistory)
		api.POST("/platform/inventory/issues", handler.issueInventory)
		api.POST("/platform/inventory/laptops/issue", handler.registerAndIssueLaptop)
		api.POST("/platform/inventory/issues/:id/return", handler.returnInventory)
		api.GET("/platform/changes", handler.listChanges)
		api.GET("/platform/incidents", handler.listIncidents)
		if security != nil {
			api.POST("/platform/services", handler.requireRoles("admin", "manager"), handler.saveService)
			api.PUT("/platform/services/:id", handler.requireRoles("admin", "manager"), handler.saveService)
			api.POST("/platform/knowledge", handler.requireRoles("admin", "manager"), handler.saveKnowledge)
			api.PUT("/platform/knowledge/:id", handler.requireRoles("admin", "manager"), handler.saveKnowledge)
			api.POST("/platform/assets", handler.requireRoles("admin", "manager"), handler.saveAsset)
			api.PUT("/platform/assets/:id", handler.requireRoles("admin", "manager"), handler.saveAsset)
			api.POST("/platform/inventory/items", handler.requireRoles("admin", "manager"), handler.createInventoryItem)
			api.PUT("/platform/inventory/items/:id", handler.requireRoles("admin", "manager"), handler.updateInventoryItem)
			api.DELETE("/platform/inventory/items/:id", handler.requireRoles("admin", "manager"), handler.archiveInventoryItem)
			api.POST("/platform/inventory/items/:id/stock", handler.requireRoles("admin", "manager"), handler.addInventoryStock)
			api.POST("/platform/inventory/issues/:id/transfer", handler.requireRoles("admin", "manager"), handler.transferInventory)
			api.POST("/platform/inventory/assistant/image", handler.requireRoles("admin", "manager"), handler.inventoryAssistantImage)
			api.POST("/platform/changes", handler.saveChange)
			api.PATCH("/platform/changes/:id/status", handler.requireRoles("admin", "manager"), handler.updateChangeStatus)
			api.POST("/platform/incidents", handler.saveIncident)
			api.PATCH("/platform/incidents/:id/status", handler.requireRoles("admin", "manager"), handler.updateIncidentStatus)
		} else {
			api.POST("/platform/services", handler.saveService)
			api.PUT("/platform/services/:id", handler.saveService)
			api.POST("/platform/knowledge", handler.saveKnowledge)
			api.PUT("/platform/knowledge/:id", handler.saveKnowledge)
			api.POST("/platform/assets", handler.saveAsset)
			api.PUT("/platform/assets/:id", handler.saveAsset)
			api.POST("/platform/inventory/items", handler.createInventoryItem)
			api.PUT("/platform/inventory/items/:id", handler.updateInventoryItem)
			api.DELETE("/platform/inventory/items/:id", handler.archiveInventoryItem)
			api.POST("/platform/inventory/items/:id/stock", handler.addInventoryStock)
			api.POST("/platform/inventory/issues/:id/transfer", handler.transferInventory)
			api.POST("/platform/inventory/assistant/image", handler.inventoryAssistantImage)
			api.POST("/platform/changes", handler.saveChange)
			api.PATCH("/platform/changes/:id/status", handler.updateChangeStatus)
			api.POST("/platform/incidents", handler.saveIncident)
			api.PATCH("/platform/incidents/:id/status", handler.updateIncidentStatus)
		}
	}

	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "page not found"})
	})
	return router
}

type inboundEmailRequest struct {
	MessageID string `json:"message_id"`
	From      string `json:"from"`
	Subject   string `json:"subject"`
	Text      string `json:"text"`
}

const authenticatedUserKey = "authenticatedUser"
const authenticatedSessionTokenKey = "authenticatedSessionToken"
const sessionCookieName = "ost_session"
const csrfCookieName = "ost_csrf"

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	OTPCode  string `json:"otp_code"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

type requestPasswordResetRequest struct {
	Identity string `json:"identity"`
}

type completePasswordResetRequest struct {
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

type createUserRequest struct {
	Username    string `json:"username"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	Role        string `json:"role"`
	Password    string `json:"password"`
}

type updateUserRequest struct {
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	Role        string `json:"role"`
	Password    string `json:"password"`
	Active      bool   `json:"active"`
}

type taskGetter interface {
	Get(ctx context.Context, id uint) (domain.Task, error)
}

type workCommentRequest struct {
	Message string `json:"message"`
}

type assistantChatRequest struct {
	Messages           []groqapi.Message `json:"messages"`
	SelectedEmployeeID string            `json:"selected_employee_id"`
	SelectedAssignee   string            `json:"selected_assignee"`
}

var assistantAssignees = []string{
	"Rupok Kumar Roy", "Towhedul Islam", "Md. Imam Hossan Chowdhury",
	"Muhammad Fokhrul Hasan", "Md. Tanvir Ahamed Sarkar", "Md. Fahad Hossen",
	"Mabubul Alam Patwary",
}

var assistantAssigneeAliases = map[string]string{
	"jaber":         "Mabubul Alam Patwary",
	"jaber patwary": "Mabubul Alam Patwary",
	"mahbubul":      "Mabubul Alam Patwary",
	"mahabubul":     "Mabubul Alam Patwary",
	"patwari":       "Mabubul Alam Patwary",
	"towhid":        "Towhedul Islam",
	"tawhid":        "Towhedul Islam",
	"towhidul":      "Towhedul Islam",
	"tawhidul":      "Towhedul Islam",
	"fakhrul":       "Muhammad Fokhrul Hasan",
	"fukrul":        "Muhammad Fokhrul Hasan",
	"fukrun":        "Muhammad Fokhrul Hasan",
	"fukrul hasan":  "Muhammad Fokhrul Hasan",
	"fukrun hasan":  "Muhammad Fokhrul Hasan",
}

type createTicketRequest struct {
	Name       string `json:"name"`
	EmployeeID string `json:"employee_id"`
	Status     string `json:"status"`
	Problem    string `json:"problem"`
	AssetTag   string `json:"asset_tag"`
	AssignedTo string `json:"assigned_to"`
	Priority   string `json:"priority"`
}

type assignTicketRequest struct {
	Assignee string `json:"assignee"`
}

type setTicketStatusRequest struct {
	Status string `json:"status"`
}

type setTicketPriorityRequest struct {
	Priority string `json:"priority"`
}

const MaxCSVExportRows = 10000

type createTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	CreatedBy   string `json:"created_by"`
	AssignedTo  string `json:"assigned_to"`
	Priority    string `json:"priority"`
	DueDate     string `json:"due_date"`
}

type updateTaskRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	CreatedBy   *string `json:"created_by"`
	AssignedTo  *string `json:"assigned_to"`
	Priority    *string `json:"priority"`
	DueDate     *string `json:"due_date"`
	Status      *string `json:"status"`
}

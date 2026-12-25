package httpapi

import (
	"context"
	"crypto/subtle"
	"errors"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"ticket-system/internal/domain"
	"ticket-system/internal/usecase"
	"time"
)

func (h *Handler) authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		username, password, ok := c.Request.BasicAuth()
		if !ok || len(username) > 256 || len(password) > 8<<10 {
			httpAuthChallenge(c)
			return
		}
		user, err := h.security.Authenticate(c.Request.Context(), username, password)
		if err != nil {
			httpAuthChallenge(c)
			return
		}
		c.Set(authenticatedUserKey, user)
		c.Next()
	}
}

func httpAuthChallenge(c *gin.Context) {
	c.Header("WWW-Authenticate", `Basic realm="Auto Ticket System", charset="UTF-8"`)
	c.AbortWithStatus(http.StatusUnauthorized)
}

func (h *Handler) sessionAuthentication() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if path == "/login" || path == "/api/auth/login" || path == "/password-reset" || path == "/api/auth/password-reset/request" || path == "/api/auth/password-reset/complete" {
			c.Next()
			return
		}
		token, tokenErr := c.Cookie(sessionCookieName)
		csrf, csrfErr := c.Cookie(csrfCookieName)
		if tokenErr != nil || csrfErr != nil {
			h.unauthorized(c)
			return
		}
		user, err := h.security.AuthenticateSession(c.Request.Context(), token, csrf)
		if err != nil {
			h.clearSessionCookies(c)
			h.unauthorized(c)
			return
		}
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead && c.Request.Method != http.MethodOptions {
			header := c.GetHeader("X-CSRF-Token")
			if len(header) != len(csrf) || subtle.ConstantTimeCompare([]byte(header), []byte(csrf)) != 1 {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "request security token is missing or invalid; refresh the page and try again"})
				return
			}
		}
		c.Set(authenticatedUserKey, user)
		c.Set(authenticatedSessionTokenKey, token)
		c.Next()
	}
}

func (h *Handler) unauthorized(c *gin.Context) {
	if strings.HasPrefix(c.Request.URL.Path, "/api/") {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "login required"})
		return
	}
	c.Redirect(http.StatusSeeOther, "/login")
	c.Abort()
}

func (h *Handler) login(c *gin.Context) {
	clientIP := c.ClientIP()
	allowed, limitErr := h.allowLoginAttempt(c.Request.Context(), clientIP, time.Now())
	if limitErr != nil {
		log.Printf("login rate limit store failed: %v", limitErr)
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sign-in is temporarily unavailable; try again shortly"})
		return
	}
	if !allowed {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "too many login attempts; wait 15 minutes and try again"})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	var request loginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "enter your username and password"})
		return
	}
	credentials, err := h.security.CreateSession(c.Request.Context(), request.Username, request.Password, request.OTPCode)
	if err != nil {
		if errors.Is(err, usecase.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "username or password is incorrect"})
			return
		}
		log.Printf("login session creation failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not sign in right now"})
		return
	}
	if err := h.resetLoginAttempts(c.Request.Context(), clientIP); err != nil {
		log.Printf("could not clear successful login rate limit: %v", err)
	}
	maxAge := int(time.Until(credentials.ExpiresAt).Seconds())
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookieName, credentials.Token, maxAge, "/", "", h.sessionCookieSecure, true)
	c.SetCookie(csrfCookieName, credentials.CSRFToken, maxAge, "/", "", h.sessionCookieSecure, false)
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"user": credentials.User, "csrf_token": credentials.CSRFToken, "expires_at": credentials.ExpiresAt})
}

func (h *Handler) logout(c *gin.Context) {
	token, _ := c.Get(authenticatedSessionTokenKey)
	if raw, ok := token.(string); ok {
		if err := h.security.RevokeSession(c.Request.Context(), raw); err != nil {
			log.Printf("session revocation failed: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not sign out"})
			return
		}
	}
	h.clearSessionCookies(c)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) changePassword(c *gin.Context) {
	user, ok := currentAuthenticatedUser(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "login required"})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	var request changePasswordRequest
	if err := c.ShouldBindJSON(&request); err != nil || request.CurrentPassword == "" || request.NewPassword == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "enter your current and new passwords"})
		return
	}
	if err := h.security.ChangePassword(c.Request.Context(), user, request.CurrentPassword, request.NewPassword); err != nil {
		switch {
		case errors.Is(err, usecase.ErrInvalidCredentials):
			c.JSON(http.StatusUnauthorized, gin.H{"error": "current password is incorrect"})
		case errors.Is(err, usecase.ErrPasswordUnchanged):
			c.JSON(http.StatusBadRequest, gin.H{"error": "choose a password you have not used for this account"})
		case errors.Is(err, usecase.ErrWeakPassword), errors.Is(err, usecase.ErrProductionPasswordPolicy), errors.Is(err, usecase.ErrPasswordTooLong):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			log.Printf("password change failed for user %d: %v", user.ID, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not change password right now"})
		}
		return
	}
	h.clearSessionCookies(c)
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"ok": true, "message": "password changed; sign in again"})
}

func (h *Handler) requestPasswordReset(c *gin.Context) {
	respond := func() {
		c.Header("Cache-Control", "no-store")
		c.JSON(http.StatusAccepted, gin.H{"ok": true, "message": "If an account matches and has a recovery email, reset instructions will be sent."})
	}
	allowed, limitErr := h.allowLoginAttempt(c.Request.Context(), "password-reset:"+c.ClientIP(), time.Now())
	if limitErr != nil {
		log.Printf("password reset rate limit store failed: %v", limitErr)
		c.Header("Retry-After", "60")
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "password recovery is temporarily unavailable; try again shortly"})
		return
	}
	if !allowed {
		c.Header("Retry-After", "900")
		respond()
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	var request requestPasswordResetRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		respond()
		return
	}
	if h.passwordResetMailer == nil || !h.passwordResetMailer.Enabled() {
		respond()
		return
	}
	recipient, token, expiresAt, err := h.security.RequestPasswordReset(c.Request.Context(), request.Identity)
	if err != nil {
		if !errors.Is(err, domain.ErrNotFound) {
			log.Printf("password reset request could not be processed")
		}
		respond()
		return
	}
	if h.publicBaseURL != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		resetURL := h.publicBaseURL + "/password-reset#token=" + url.QueryEscape(token)
		if err := h.passwordResetMailer.SendPasswordReset(ctx, recipient, resetURL, expiresAt); err != nil {
			log.Printf("password reset email delivery failed")
		}
		cancel()
	}
	respond()
}

func (h *Handler) completePasswordReset(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	var request completePasswordResetRequest
	if err := c.ShouldBindJSON(&request); err != nil || request.Token == "" || request.NewPassword == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "reset link is invalid or expired; request a new one"})
		return
	}
	user, err := h.security.CompletePasswordResetWithUser(c.Request.Context(), request.Token, request.NewPassword)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrInvalidPasswordReset):
			c.JSON(http.StatusBadRequest, gin.H{"error": "reset link is invalid or expired; request a new one"})
		case errors.Is(err, usecase.ErrWeakPassword), errors.Is(err, usecase.ErrProductionPasswordPolicy), errors.Is(err, usecase.ErrPasswordTooLong):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			log.Printf("password reset completion failed")
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not reset password right now"})
		}
		return
	}
	userAgent := c.Request.UserAgent()
	if len(userAgent) > 256 {
		userAgent = userAgent[:256]
	}
	if err := h.security.RecordAudit(c.Request.Context(), domain.AuditEvent{
		UserID: user.ID, Username: user.Username, Role: user.Role,
		Action: c.Request.Method, Resource: c.Request.URL.Path, StatusCode: http.StatusOK,
		IPAddress: c.ClientIP(), UserAgent: userAgent, CreatedAt: time.Now().UTC(),
	}); err != nil {
		log.Printf("could not record password reset audit event for user %d", user.ID)
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"ok": true, "message": "password reset; sign in with the new password"})
}

func (h *Handler) mfaStatus(c *gin.Context) {
	user, ok := currentAuthenticatedUser(c)
	if !ok {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	enabled, err := h.security.MFAStatus(c.Request.Context(), user.ID)
	if err != nil {
		log.Printf("MFA status lookup failed for user %d: %v", user.ID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load MFA status"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"enabled": enabled})
}

func (h *Handler) beginMFASetup(c *gin.Context) {
	user, ok := currentAuthenticatedUser(c)
	if !ok {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	secret, uri, err := h.security.BeginMFASetup(c.Request.Context(), user)
	if err != nil {
		if errors.Is(err, usecase.ErrMFAAlreadyEnabled) {
			c.JSON(http.StatusConflict, gin.H{"error": "MFA is already enabled"})
			return
		}
		if errors.Is(err, usecase.ErrMFAUnavailable) {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "set MFA_ENCRYPTION_KEY before enrolling an authenticator"})
			return
		}
		log.Printf("MFA setup failed for user %d: %v", user.ID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not start MFA setup"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"secret": secret, "otpauth_uri": uri})
}

func (h *Handler) confirmMFASetup(c *gin.Context) {
	user, ok := currentAuthenticatedUser(c)
	if !ok {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	var request struct {
		Code string `json:"code"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "enter the six-digit authenticator code"})
		return
	}
	if err := h.security.ConfirmMFASetup(c.Request.Context(), user, request.Code); err != nil {
		if errors.Is(err, usecase.ErrMFAInvalidCode) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "authenticator code is incorrect or expired"})
			return
		}
		if errors.Is(err, usecase.ErrMFAAlreadyEnabled) {
			c.JSON(http.StatusConflict, gin.H{"error": "MFA is already enabled"})
			return
		}
		log.Printf("MFA confirmation failed for user %d: %v", user.ID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not enable MFA"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"enabled": true, "message": "MFA enabled. Sign in again using your authenticator code."})
}

func (h *Handler) disableMFA(c *gin.Context) {
	user, ok := currentAuthenticatedUser(c)
	if !ok {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	var request struct {
		Password string `json:"password"`
		Code     string `json:"code"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "enter your password and authenticator code"})
		return
	}
	if err := h.security.DisableMFA(c.Request.Context(), user, request.Password, request.Code); err != nil {
		if errors.Is(err, usecase.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "password or authenticator code is incorrect"})
			return
		}
		if errors.Is(err, usecase.ErrMFAInvalidCode) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "authenticator code is incorrect or expired"})
			return
		}
		log.Printf("MFA disable failed for user %d: %v", user.ID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not disable MFA"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"enabled": false, "message": "MFA disabled. All sessions have been signed out."})
}

func (h *Handler) clearSessionCookies(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookieName, "", -1, "/", "", h.sessionCookieSecure, true)
	c.SetCookie(csrfCookieName, "", -1, "/", "", h.sessionCookieSecure, false)
}

func (h *Handler) allowLoginAttempt(ctx context.Context, ip string, now time.Time) (bool, error) {
	if h.rateLimiter != nil {
		return h.rateLimiter.Allow(ctx, "login:"+ip, 20, 15*time.Minute, now)
	}
	h.loginMu.Lock()
	defer h.loginMu.Unlock()
	if h.loginFailures == nil {
		h.loginFailures = make(map[string]loginRateEntry)
	}
	if h.loginLastCleanup.IsZero() || now.Sub(h.loginLastCleanup) >= rateLimitCleanupInterval {
		for knownIP, entry := range h.loginFailures {
			if now.Sub(entry.window) > 15*time.Minute {
				delete(h.loginFailures, knownIP)
			}
		}
		h.loginLastCleanup = now
	}
	if _, exists := h.loginFailures[ip]; !exists && len(h.loginFailures) >= maxRateLimitEntries {
		evictOldestLoginRateEntry(h.loginFailures)
	}
	entry := h.loginFailures[ip]
	if now.Sub(entry.window) > 15*time.Minute || entry.window.IsZero() {
		entry = loginRateEntry{window: now}
	}
	if entry.count >= 20 {
		return false, nil
	}
	entry.count++
	h.loginFailures[ip] = entry
	return true, nil
}

func evictOldestLoginRateEntry(entries map[string]loginRateEntry) {
	oldestKey := ""
	var oldest time.Time
	for key, entry := range entries {
		if oldestKey == "" || entry.window.Before(oldest) {
			oldestKey, oldest = key, entry.window
		}
	}
	if oldestKey != "" {
		delete(entries, oldestKey)
	}
}

func (h *Handler) resetLoginAttempts(ctx context.Context, ip string) error {
	if h.rateLimiter != nil {
		return h.rateLimiter.Clear(ctx, "login:"+ip)
	}
	h.loginMu.Lock()
	delete(h.loginFailures, ip)
	h.loginMu.Unlock()
	return nil
}

func (h *Handler) requireRoles(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}
	return func(c *gin.Context) {
		value, exists := c.Get(authenticatedUserKey)
		user, valid := value.(domain.User)
		if !exists || !valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
			return
		}
		if _, ok := allowed[user.Role]; !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "your role cannot access this resource"})
			return
		}
		c.Next()
	}
}

func (h *Handler) currentUser(c *gin.Context) {
	user, ok := currentAuthenticatedUser(c)
	if ok {
		c.JSON(http.StatusOK, gin.H{"user": user})
		return
	}
	username, _, basicAuth := c.Request.BasicAuth()
	if basicAuth && strings.TrimSpace(username) != "" {
		c.JSON(http.StatusOK, gin.H{"user": gin.H{"username": username, "display_name": username}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": gin.H{"username": "", "display_name": "Anonymous user"}})
}

func (h *Handler) listUsers(c *gin.Context) {
	users, err := h.security.ListUsers(c.Request.Context())
	if err != nil {
		log.Printf("user list failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load users"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"users": users})
}

func (h *Handler) createUser(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	var request createUserRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user details"})
		return
	}
	user, err := h.security.CreateUser(c.Request.Context(), domain.UserInput{
		Username: request.Username, Email: request.Email, DisplayName: request.DisplayName,
		Role: request.Role, Password: request.Password, Active: true,
	})
	if err != nil {
		writeSecurityError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"user": user})
}

func (h *Handler) updateUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	var request updateUserRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user details"})
		return
	}
	user, err := h.security.UpdateUser(c.Request.Context(), uint(id), domain.UserUpdate{
		Email: request.Email, DisplayName: request.DisplayName, Role: request.Role,
		Password: request.Password, Active: request.Active,
	})
	if err != nil {
		writeSecurityError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": user})
}

func (h *Handler) listAudit(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	events, err := h.security.ListAudit(c.Request.Context(), limit)
	if err != nil {
		log.Printf("audit list failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load audit history"})
		return
	}
	if user, ok := currentAuthenticatedUser(c); ok && user.Role != "admin" {
		visible := events[:0]
		for _, event := range events {
			if event.Resource == "/api/auth/password" || event.Resource == "/api/auth/password-reset/complete" {
				continue
			}
			visible = append(visible, event)
		}
		events = visible
	}
	c.JSON(http.StatusOK, gin.H{"events": events})
}

func (h *Handler) listPasswordChanges(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	events, err := h.security.ListPasswordChanges(c.Request.Context(), limit)
	if err != nil {
		log.Printf("password change history list failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load password change history"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"events": events})
}

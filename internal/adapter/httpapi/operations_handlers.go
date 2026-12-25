package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"io"
	"log"
	"net/http"
	"net/mail"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"ticket-system/internal/domain"
	"ticket-system/internal/usecase"
	"time"
)

// inboundEmail accepts a small provider-neutral JSON envelope. The upstream
// mail provider should sign: unix_timestamp + "." + raw_request_body using HMAC-SHA256.
func (h *Handler) inboundEmail(c *gin.Context) {
	if len(h.emailWebhookSecret) < 32 || h.platform == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "email integration is not configured"})
		return
	}
	timestamp := strings.TrimSpace(c.GetHeader("X-Email-Timestamp"))
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, (1<<20)+1))
	if err != nil || len(body) > 1<<20 {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "email payload is too large"})
		return
	}
	if !verifyEmailWebhookSignature(h.emailWebhookSecret, timestamp, c.GetHeader("X-Email-Signature"), body, time.Now()) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired email signature"})
		return
	}
	var message inboundEmailRequest
	if err := json.Unmarshal(body, &message); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid email payload"})
		return
	}
	message.MessageID = strings.TrimSpace(strings.Trim(message.MessageID, "<>"))
	message.Subject = strings.TrimSpace(message.Subject)
	message.Text = strings.TrimSpace(message.Text)
	if message.MessageID == "" || message.From == "" || (message.Subject == "" && message.Text == "") || len([]rune(message.Text)) > 30000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "message_id, from, and email content are required"})
		return
	}
	address, err := mail.ParseAddress(message.From)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "from must contain a valid email address"})
		return
	}
	var employee *domain.Employee
	for _, candidate := range h.tickets.ListEmployees() {
		if strings.EqualFold(strings.TrimSpace(candidate.Email), address.Address) {
			if employee != nil && employee.EmployeeID != candidate.EmployeeID {
				c.JSON(http.StatusConflict, gin.H{"error": "sender email matches more than one employee"})
				return
			}
			match := candidate
			employee = &match
		}
	}
	if employee == nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "sender email is not in the employee directory"})
		return
	}
	threadNumber := strings.ToUpper(inboundTicketReference.FindString(message.Subject))
	var threadTicket domain.Ticket
	if threadNumber != "" {
		threadTicket, err = h.tickets.Get(c.Request.Context(), threadNumber)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "ticket reference in email subject was not found"})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load referenced ticket"})
			}
			return
		}
		if !strings.EqualFold(strings.TrimSpace(threadTicket.Email), address.Address) {
			c.JSON(http.StatusForbidden, gin.H{"error": "sender does not match the requester for this ticket"})
			return
		}
		if h.activities == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "ticket reply threading is not available"})
			return
		}
	}
	if !h.claimInboundEmail(c, message.MessageID) {
		return
	}
	if threadNumber != "" {
		reply := strings.Join(nonEmptyParts(message.Subject, message.Text), "\n\n")
		if len([]rune(reply)) > 2000 {
			reply = string([]rune(reply)[:2000])
		}
		actor := domain.User{DisplayName: employee.Name, Role: "email"}
		if _, err := h.activities.Record(c.Request.Context(), actor, "ticket", threadTicket.ID, "comment", reply); err != nil {
			_ = h.platform.ReleaseInboundEmail(c.Request.Context(), message.MessageID)
			log.Printf("email reply history insert failed for %s: %v", threadNumber, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not attach reply to ticket"})
			return
		}
		if err := h.platform.CompleteInboundEmail(c.Request.Context(), message.MessageID, threadTicket.TicketNumber); err != nil {
			log.Printf("email reply receipt finalization failed for %s: %v", threadNumber, err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "reply was saved but receipt could not be finalized"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true, "reply": true, "ticket_number": threadTicket.TicketNumber})
		return
	}
	problem := strings.Join(nonEmptyParts(message.Subject, message.Text), "\n\n")
	if len([]rune(problem)) > 2000 {
		problem = string([]rune(problem)[:2000])
	}
	ticket, _, err := h.tickets.Create(c.Request.Context(), usecase.CreateTicketInput{
		Name: employee.Name, EmployeeID: employee.EmployeeID, Status: domain.StatusPending,
		Problem: problem, CreatedBy: "Email integration",
	})
	if err != nil {
		_ = h.platform.ReleaseInboundEmail(c.Request.Context(), message.MessageID)
		log.Printf("email integration ticket creation failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create ticket from email"})
		return
	}
	if err := h.platform.CompleteInboundEmail(c.Request.Context(), message.MessageID, ticket.TicketNumber); err != nil {
		log.Printf("email integration event completion failed for %s: %v", ticket.TicketNumber, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ticket was created but email receipt could not be finalized"})
		return
	}
	h.notifyTicketEvent(c.Request.Context(), ticket, "created", ticket.EmployeeName+": "+ticket.Problem+" · Assigned to: "+ticket.AssignedTo)
	c.JSON(http.StatusCreated, gin.H{"ok": true, "duplicate": false, "ticket": toView(ticket, false)})
}

func (h *Handler) claimInboundEmail(c *gin.Context, messageID string) bool {
	claimed, err := h.platform.ClaimInboundEmail(c.Request.Context(), messageID)
	if err != nil {
		log.Printf("email integration claim failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not accept email message"})
		return false
	}
	if !claimed {
		ticketNumber, completed, statusErr := h.platform.InboundEmailStatus(c.Request.Context(), messageID)
		if statusErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not check email delivery state"})
			return false
		}
		if !completed {
			c.Header("Retry-After", "60")
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "message is being processed; retry later"})
			return false
		}
		c.JSON(http.StatusOK, gin.H{"ok": true, "duplicate": true, "ticket_number": ticketNumber})
		return false
	}
	return true
}

func verifyEmailWebhookSignature(secret, timestamp, supplied string, body []byte, now time.Time) bool {
	if len(secret) < 32 {
		return false
	}
	unix, err := strconv.ParseInt(strings.TrimSpace(timestamp), 10, 64)
	if err != nil {
		return false
	}
	signedAt := time.Unix(unix, 0)
	if now.Sub(signedAt) > 5*time.Minute || signedAt.Sub(now) > 5*time.Minute {
		return false
	}
	supplied = strings.TrimPrefix(strings.TrimSpace(supplied), "sha256=")
	signature, err := hex.DecodeString(supplied)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(strings.TrimSpace(timestamp) + "."))
	_, _ = mac.Write(body)
	return hmac.Equal(signature, mac.Sum(nil))
}

func nonEmptyParts(values ...string) []string {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			parts = append(parts, value)
		}
	}
	return parts
}

func (h *Handler) listServices(c *gin.Context) {
	items, err := h.platform.Services(c.Request.Context(), isPlatformManager(c))
	if err != nil {
		platformFailure(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"services": items})
}

func (h *Handler) saveService(c *gin.Context) {
	var item domain.ServiceCatalogItem
	if !bindPlatformJSON(c, &item) {
		return
	}
	if c.Request.Method == http.MethodPost {
		item.ID = 0
	} else if !pathID(c, &item.ID) {
		return
	}
	saved, err := h.platform.SaveService(c.Request.Context(), item)
	if err != nil {
		platformFailure(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"service": saved})
}

func (h *Handler) listKnowledge(c *gin.Context) {
	items, err := h.platform.Articles(c.Request.Context(), c.Query("q"), isPlatformManager(c))
	if err != nil {
		platformFailure(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"articles": items})
}

func (h *Handler) saveKnowledge(c *gin.Context) {
	var item domain.KnowledgeArticle
	if !bindPlatformJSON(c, &item) {
		return
	}
	if c.Request.Method == http.MethodPost {
		item.ID = 0
	} else if !pathID(c, &item.ID) {
		return
	}
	saved, err := h.platform.SaveArticle(c.Request.Context(), item)
	if err != nil {
		platformFailure(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"article": saved})
}

func (h *Handler) listAssets(c *gin.Context) {
	items, err := h.platform.Assets(c.Request.Context(), c.Query("q"))
	if err != nil {
		platformFailure(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"assets": items})
}

func (h *Handler) saveAsset(c *gin.Context) {
	var item domain.Asset
	if !bindPlatformJSON(c, &item) {
		return
	}
	if c.Request.Method == http.MethodPost {
		item.ID = 0
	} else if !pathID(c, &item.ID) {
		return
	}
	saved, err := h.platform.SaveAsset(c.Request.Context(), item)
	if err != nil {
		platformFailure(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"asset": saved})
}

func (h *Handler) inventoryOverview(c *gin.Context) {
	overview, err := h.platform.InventoryOverview(c.Request.Context(), c.Query("q"), c.Query("category"))
	if err != nil {
		platformFailure(c, err)
		return
	}
	c.JSON(http.StatusOK, overview)
}

func (h *Handler) inventoryMovementHistory(c *gin.Context) {
	limit, offset, ok := inventoryHistoryPagination(c, 25, 200)
	if !ok {
		return
	}
	page, err := h.platform.InventoryMovementHistory(c.Request.Context(), c.Query("q"), c.Query("category"), c.Query("type"), c.Query("from"), c.Query("to"), limit, offset)
	if err != nil {
		platformFailure(c, err)
		return
	}
	c.JSON(http.StatusOK, page)
}

func (h *Handler) exportInventoryMovementHistory(c *gin.Context) {
	page, err := h.platform.InventoryMovementHistory(c.Request.Context(), c.Query("q"), c.Query("category"), c.Query("type"), c.Query("from"), c.Query("to"), 10000, 0)
	if err != nil {
		platformFailure(c, err)
		return
	}
	rows := make([][]string, 0, len(page.Movements))
	for _, movement := range page.Movements {
		department, employeePhone := movement.Department, movement.EmployeePhone
		if movement.EmployeeName != "" {
			if department == "" {
				department = "Not recorded"
			}
			if employeePhone == "" {
				employeePhone = "Not recorded"
			}
		}
		rows = append(rows, []string{
			strconv.FormatUint(uint64(movement.ID), 10), movement.CreatedAt.In(time.FixedZone("Asia/Dhaka", 6*60*60)).Format(time.RFC3339),
			movement.MovementType, movement.ItemName, movement.Category, strconv.Itoa(movement.Quantity),
			movement.EmployeeName, movement.EmployeeID, department, employeePhone, movement.AssignmentType, movement.ActorName,
			movement.Notes, strconv.FormatUint(uint64(movement.IssueID), 10), movement.AutoTicketNumber,
		})
	}
	writeCSVResponse(c, "inventory-history-"+time.Now().UTC().Format("20060102-150405")+".csv", []string{
		"Movement ID", "Created at (Asia/Dhaka)", "Movement", "Equipment", "Category", "Quantity",
		"Employee", "Employee ID", "Department", "Employee phone", "Assignment type", "Given by / recorded by", "Notes", "Issue ID", "Auto ticket number",
	}, rows)
}

func inventoryHistoryPagination(c *gin.Context, defaultLimit, maxLimit int) (int, int, bool) {
	limit, offset := defaultLimit, 0
	if value := c.Query("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > maxLimit {
			c.JSON(http.StatusBadRequest, gin.H{"error": "history page size is invalid"})
			return 0, 0, false
		}
		limit = parsed
	}
	if value := c.Query("offset"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 0 || parsed > 1000000 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "history page offset is invalid"})
			return 0, 0, false
		}
		offset = parsed
	}
	return limit, offset, true
}

func (h *Handler) inventorySummary(c *gin.Context) {
	summary, err := h.platform.InventorySummary(c.Request.Context())
	if err != nil {
		platformFailure(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"summary": summary})
}

func (h *Handler) operationsHealth(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	databaseOK := h.tickets != nil
	if databaseOK && h.healthCheck != nil {
		databaseOK = h.healthCheck(ctx) == nil
	}
	backup := h.backupHealthStatus()
	employees := domain.EmployeeDirectoryStatus{Status: "unavailable"}
	if h.tickets != nil {
		employees = h.tickets.EmployeeDirectoryStatus()
	}
	status := "healthy"
	if !databaseOK || backup["status"] != "ok" || employees.Status != "ready" || h.emailStatus == "incomplete" {
		status = "attention"
	}
	c.JSON(http.StatusOK, gin.H{
		"status":             status,
		"checked_at":         time.Now().UTC().Format(time.RFC3339),
		"database":           gin.H{"status": map[bool]string{true: "connected", false: "unavailable"}[databaseOK]},
		"backup":             backup,
		"employee_directory": employees,
		"email":              gin.H{"status": h.emailStatus, "required": h.emailRequired},
	})
}

func (h *Handler) readiness(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	databaseOK := h.tickets != nil
	if databaseOK && h.healthCheck != nil {
		databaseOK = h.healthCheck(ctx) == nil
	}
	backupOK := h.backupHealthStatus()["status"] == "ok"
	employeeStatus := "unavailable"
	if h.tickets != nil {
		employeeStatus = h.tickets.EmployeeDirectoryStatus().Status
	}
	ready := databaseOK && backupOK && employeeStatus == "ready" && h.emailStatus != "incomplete"
	statusCode := http.StatusOK
	if !ready {
		statusCode = http.StatusServiceUnavailable
	}
	c.JSON(statusCode, gin.H{"ok": ready, "checked_at": time.Now().UTC().Format(time.RFC3339)})
}

func (h *Handler) backupHealthStatus() gin.H {
	if strings.TrimSpace(h.backupDir) == "" {
		return gin.H{"status": "not_configured", "message": "Backup directory is not mounted in this app."}
	}
	entries, err := os.ReadDir(h.backupDir)
	if err != nil {
		return gin.H{"status": "unavailable", "message": "Backup storage cannot be read."}
	}
	stamp := ""
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasSuffix(name, ".offsite.complete") {
			continue
		}
		if !entry.IsDir() && strings.HasSuffix(name, ".complete") {
			candidate := strings.TrimSuffix(name, ".complete")
			if candidate > stamp {
				stamp = candidate
			}
		}
	}
	if stamp == "" {
		return gin.H{"status": "never_completed", "message": "No completed database and attachment backup was found."}
	}
	markerPath := filepath.Join(h.backupDir, stamp+".complete")
	marker, err := os.Stat(markerPath)
	if err != nil {
		return gin.H{"status": "unavailable", "message": "The latest backup marker cannot be read."}
	}
	for _, name := range []string{stamp + ".dump", stamp + "-attachments.tar.gz"} {
		info, statErr := os.Stat(filepath.Join(h.backupDir, name))
		if statErr != nil || info.Size() == 0 {
			return gin.H{"status": "incomplete", "last_success_at": marker.ModTime().UTC().Format(time.RFC3339), "message": "The latest backup set is missing a database or attachment archive."}
		}
	}
	interval := h.backupInterval
	if interval < time.Minute {
		interval = 24 * time.Hour
	}
	age := time.Since(marker.ModTime())
	if age < 0 {
		age = 0
	}
	status := "ok"
	if age > interval+time.Hour {
		status = "stale"
	}
	result := gin.H{
		"status":                    status,
		"last_success_at":           marker.ModTime().UTC().Format(time.RFC3339),
		"age_seconds":               int64(age.Seconds()),
		"expected_interval_seconds": int64(interval.Seconds()),
	}
	if h.offsiteBackupRequired {
		offsitePath := filepath.Join(h.backupDir, stamp+".offsite.complete")
		offsiteMarker, offsiteErr := os.Stat(offsitePath)
		offsiteStatus := "missing"
		var offsiteAt string
		if offsiteErr == nil {
			offsiteAge := time.Since(offsiteMarker.ModTime())
			if offsiteAge < 0 {
				offsiteAge = 0
			}
			offsiteAt = offsiteMarker.ModTime().UTC().Format(time.RFC3339)
			offsiteStatus = "ok"
			if offsiteAge > interval+time.Hour {
				offsiteStatus = "stale"
			}
		}
		result["offsite"] = gin.H{"required": true, "status": offsiteStatus, "last_success_at": offsiteAt}
		if offsiteStatus != "ok" {
			result["status"] = "attention"
		}
	} else {
		result["offsite"] = gin.H{"required": false, "status": "optional"}
	}
	return result
}

func (h *Handler) createInventoryItem(c *gin.Context) {
	var item domain.InventoryItem
	if !bindPlatformJSON(c, &item) {
		return
	}
	saved, err := h.platform.CreateInventoryItem(c.Request.Context(), item, currentCreatorName(c))
	if err != nil {
		platformFailure(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"item": saved})
}

func (h *Handler) updateInventoryItem(c *gin.Context) {
	var item domain.InventoryItem
	if !bindPlatformJSON(c, &item) {
		return
	}
	if !pathID(c, &item.ID) {
		return
	}
	saved, err := h.platform.UpdateInventoryItem(c.Request.Context(), item, currentCreatorName(c))
	if err != nil {
		platformFailure(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"item": saved})
}

func (h *Handler) archiveInventoryItem(c *gin.Context) {
	itemID, ok := parsePathID(c)
	if !ok {
		return
	}
	item, err := h.platform.ArchiveInventoryItem(c.Request.Context(), itemID, currentCreatorName(c))
	if err != nil {
		platformFailure(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"item": item})
}

func (h *Handler) addInventoryStock(c *gin.Context) {
	itemID, ok := parsePathID(c)
	if !ok {
		return
	}
	var request struct {
		Quantity int    `json:"quantity"`
		Notes    string `json:"notes"`
	}
	if !bindPlatformJSON(c, &request) {
		return
	}
	item, err := h.platform.AddInventoryStock(c.Request.Context(), itemID, request.Quantity, currentCreatorName(c), request.Notes)
	if err != nil {
		platformFailure(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"item": item})
}

func (h *Handler) inventoryAssistantImage(c *gin.Context) {
	if h.assistant == nil || !h.assistant.Enabled() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Photo entry needs the configured Groq vision API. Text entry and manual registration are still available."})
		return
	}
	if !h.allowAssistantRequest(c.Request.Context(), "inventory:"+c.ClientIP(), time.Now()) {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Inventory photo assistant is busy. Wait a minute and try again."})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 9<<20)
	if err := c.Request.ParseMultipartForm(8 << 20); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Choose an image smaller than 8 MB and try again."})
		return
	}
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Attach a photo of one inventory item or one receipt line."})
		return
	}
	defer file.Close()
	if header.Size > 8<<20 {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "Choose an image smaller than 8 MB."})
		return
	}
	image, err := io.ReadAll(io.LimitReader(file, (8<<20)+1))
	if err != nil || len(image) == 0 || len(image) > 8<<20 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "The selected image could not be read. Choose a photo smaller than 8 MB."})
		return
	}
	mediaType := http.DetectContentType(image)
	switch mediaType {
	case "image/jpeg", "image/png", "image/webp":
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Use a JPG, PNG, or WebP image."})
		return
	}
	note := strings.TrimSpace(c.PostForm("note"))
	if len([]rune(note)) > 800 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Keep the photo note under 800 characters."})
		return
	}
	details, err := h.assistant.ExtractInventoryImage(c.Request.Context(), mediaType, image, note)
	if err != nil {
		log.Printf("inventory photo extraction failed: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "The photo could not be read. Try a clearer image or enter the item manually."})
		return
	}
	if !details.Ready {
		reason := strings.TrimSpace(details.Reason)
		if reason == "" {
			reason = "I could not read one inventory item clearly. Try a closer photo or use the manual form."
		}
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": reason})
		return
	}
	details.Category = normalizeInventoryAssistantCategory(details.Category)
	details.Name = strings.TrimSpace(details.Name)
	if !validInventoryAssistantCategory(details.Category) || details.Name == "" {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "I could not identify the item type and name clearly. Try a closer photo or use the manual form."})
		return
	}
	if details.Quantity < 1 || details.Quantity > 1000000 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "The photo did not give a reliable quantity. Add the quantity in the note or use the manual form."})
		return
	}
	if details.MinimumStock < 0 {
		details.MinimumStock = 0
	}
	if !domain.IsSerializedInventoryCategory(details.Category) && details.MinimumStock == 0 {
		details.MinimumStock = 2
	}
	if domain.IsSerializedInventoryCategory(details.Category) && (details.Quantity != 1 || strings.TrimSpace(details.AssetTag) == "") {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "For a laptop or PC entry, the photo must show one device and its asset tag. You can add it with the manual form."})
		return
	}

	actor := currentCreatorName(c)
	if !domain.IsSerializedInventoryCategory(details.Category) {
		overview, overviewErr := h.platform.InventoryOverview(c.Request.Context(), "", details.Category)
		if overviewErr != nil {
			platformFailure(c, overviewErr)
			return
		}
		for _, existing := range overview.Items {
			if existing.IsSerialized {
				continue
			}
			if normalizeInventoryAssistantText(existing.Name) == normalizeInventoryAssistantText(details.Name) ||
				(details.SKU != "" && strings.EqualFold(existing.SKU, details.SKU)) {
				item, addErr := h.platform.AddInventoryStock(c.Request.Context(), existing.ID, details.Quantity, actor, "Added from inventory photo assistant.")
				if addErr != nil {
					platformFailure(c, addErr)
					return
				}
				c.JSON(http.StatusOK, gin.H{"item": item, "action": "stock_added", "reply": fmt.Sprintf("Added %d %s to %s stock.", details.Quantity, details.Category, item.Name)})
				return
			}
		}
	}
	item, err := h.platform.CreateInventoryItem(c.Request.Context(), domain.InventoryItem{
		Name: details.Name, Category: details.Category, Manufacturer: details.Manufacturer,
		Model: details.Model, SKU: details.SKU, AssetTag: details.AssetTag,
		SerialNumber: details.SerialNumber, TotalQuantity: details.Quantity,
		MinimumStock: details.MinimumStock, Notes: details.Notes,
	}, actor)
	if err != nil {
		platformFailure(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"item": item, "action": "registered", "reply": fmt.Sprintf("Registered %s in inventory (%d unit(s)).", item.Name, item.TotalQuantity)})
}

func normalizeInventoryAssistantCategory(category string) string {
	category = strings.ToLower(strings.TrimSpace(category))
	category = strings.ReplaceAll(category, " ", "")
	switch category {
	case "laptop", "notebook":
		return "laptop"
	case "keyboard", "keyboards":
		return "keyboard"
	case "mouse", "mice":
		return "mouse"
	case "headphone", "headphones", "headset":
		return "headphone"
	case "webcam", "webcams", "camera":
		return "webcam"
	case "monitor", "monitors", "display", "displays", "screen", "screens":
		return "monitor"
	case "pc", "pcs", "desktop", "desktoppc", "desktopcomputer", "computer", "computers", "personalcomputer":
		return "pc"
	case "ssd", "ssds", "solidstatedrive", "solidstatedisk":
		return "ssd"
	case "hdd", "hdds", "harddrive", "harddrives", "harddisk", "harddisks":
		return "hdd"
	case "other":
		return "other"
	default:
		return category
	}
}

func validInventoryAssistantCategory(category string) bool {
	switch category {
	case "laptop", "keyboard", "mouse", "headphone", "webcam", "monitor", "pc", "ssd", "hdd", "other":
		return true
	default:
		return false
	}
}

func normalizeInventoryAssistantText(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	return strings.Join(strings.Fields(value), " ")
}

func (h *Handler) issueInventory(c *gin.Context) {
	var request domain.InventoryIssue
	if !bindPlatformJSON(c, &request) {
		return
	}
	issue, err := h.platform.IssueInventory(c.Request.Context(), request, currentCreatorName(c))
	if err != nil {
		platformFailure(c, err)
		return
	}
	h.notifyLaptopIssueAcceptance(c.Request.Context(), issue)
	c.JSON(http.StatusCreated, gin.H{"issue": issue})
}

func (h *Handler) registerAndIssueLaptop(c *gin.Context) {
	var request struct {
		Item  domain.InventoryItem  `json:"item"`
		Issue domain.InventoryIssue `json:"issue"`
	}
	if !bindPlatformJSON(c, &request) {
		return
	}
	issue, err := h.platform.RegisterAndIssueLaptop(c.Request.Context(), request.Item, request.Issue, currentCreatorName(c))
	if err != nil {
		platformFailure(c, err)
		return
	}
	h.notifyLaptopIssueAcceptance(c.Request.Context(), issue)
	c.JSON(http.StatusCreated, gin.H{"issue": issue})
}

func (h *Handler) returnInventory(c *gin.Context) {
	issueID, ok := parsePathID(c)
	if !ok {
		return
	}
	var request struct {
		Quantity int    `json:"quantity"`
		Notes    string `json:"notes"`
	}
	if !bindPlatformJSON(c, &request) {
		return
	}
	issue, err := h.platform.ReturnInventory(c.Request.Context(), issueID, request.Quantity, currentCreatorName(c), request.Notes)
	if err != nil {
		platformFailure(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"issue": issue})
}

func (h *Handler) transferInventory(c *gin.Context) {
	issueID, ok := parsePathID(c)
	if !ok {
		return
	}
	var recipient domain.InventoryIssue
	if !bindPlatformJSON(c, &recipient) {
		return
	}
	issue, err := h.platform.TransferInventory(c.Request.Context(), issueID, recipient, currentCreatorName(c))
	if err != nil {
		platformFailure(c, err)
		return
	}
	h.notifyLaptopIssueAcceptance(c.Request.Context(), issue)
	c.JSON(http.StatusOK, gin.H{"issue": issue})
}

func (h *Handler) notifyLaptopIssueAcceptance(ctx context.Context, issue domain.InventoryIssue) {
	notifier, ok := h.notifications.(InventoryIssueNotifier)
	if !ok || issue.Category != "laptop" || issue.AssignmentType != "temporary" && issue.AssignmentType != "permanent" {
		return
	}
	if err := notifier.NotifyLaptopIssueAcceptance(ctx, issue); err != nil {
		log.Printf("could not create laptop receipt notification for issue %d: %v", issue.ID, err)
	}
}

func (h *Handler) listChanges(c *gin.Context) {
	items, err := h.platform.Changes(c.Request.Context(), c.Query("status"))
	if err != nil {
		platformFailure(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"changes": items})
}

func (h *Handler) saveChange(c *gin.Context) {
	var item domain.ChangeRequest
	if !bindPlatformJSON(c, &item) {
		return
	}
	user, ok := c.Get(authenticatedUserKey)
	if creator, valid := user.(domain.User); ok && valid && strings.TrimSpace(item.RequestedBy) == "" {
		item.RequestedBy = creator.DisplayName
	}
	item.ID = 0
	saved, err := h.platform.SaveChange(c.Request.Context(), item, true)
	if err != nil {
		platformFailure(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"change": saved})
}

func (h *Handler) updateChangeStatus(c *gin.Context) {
	var payload struct {
		Status string `json:"status"`
	}
	if !bindPlatformJSON(c, &payload) {
		return
	}
	id, ok := parsePathID(c)
	if !ok {
		return
	}
	updated, err := h.platform.SetChangeStatus(c.Request.Context(), id, payload.Status)
	if err != nil {
		platformFailure(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"change": updated})
}

func (h *Handler) listIncidents(c *gin.Context) {
	items, err := h.platform.Incidents(c.Request.Context(), c.Query("type"), c.Query("status"))
	if err != nil {
		platformFailure(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"records": items})
}

func (h *Handler) saveIncident(c *gin.Context) {
	var item domain.IncidentRecord
	if !bindPlatformJSON(c, &item) {
		return
	}
	item.ID = 0
	if user, ok := c.Get(authenticatedUserKey); ok {
		if creator, valid := user.(domain.User); valid && strings.TrimSpace(item.Owner) == "" {
			item.Owner = creator.DisplayName
		}
	}
	saved, err := h.platform.SaveIncident(c.Request.Context(), item, true)
	if err != nil {
		platformFailure(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"record": saved})
}

func (h *Handler) updateIncidentStatus(c *gin.Context) {
	var payload struct {
		Status string `json:"status"`
	}
	if !bindPlatformJSON(c, &payload) {
		return
	}
	id, ok := parsePathID(c)
	if !ok {
		return
	}
	updated, err := h.platform.SetIncidentStatus(c.Request.Context(), id, payload.Status)
	if err != nil {
		platformFailure(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"record": updated})
}

func bindPlatformJSON(c *gin.Context, target any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 256*1024)
	if err := c.ShouldBindJSON(target); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body"})
		return false
	}
	return true
}

func parsePathID(c *gin.Context) (uint, bool) {
	value, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || value == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid record id"})
		return 0, false
	}
	return uint(value), true
}

func pathID(c *gin.Context, target *uint) bool {
	id, ok := parsePathID(c)
	if ok {
		*target = id
	}
	return ok
}

func isPlatformManager(c *gin.Context) bool {
	value, ok := c.Get(authenticatedUserKey)
	if !ok {
		return false
	}
	user, ok := value.(domain.User)
	return ok && (user.Role == "admin" || user.Role == "manager")
}

func platformFailure(c *gin.Context, err error) {
	if errors.Is(err, usecase.ErrInvalidPlatformInput) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "check the required fields and allowed values"})
		return
	}
	if errors.Is(err, domain.ErrInventoryUnavailable) {
		c.JSON(http.StatusConflict, gin.H{"error": "available stock is lower than the requested quantity; refresh inventory and try again"})
		return
	}
	if errors.Is(err, domain.ErrInventoryAssigned) {
		c.JSON(http.StatusConflict, gin.H{"error": "return all equipment assigned to employees before removing this item from active inventory"})
		return
	}
	if errors.Is(err, domain.ErrInventoryIssueClosed) {
		c.JSON(http.StatusConflict, gin.H{"error": "this issue has already been fully returned"})
		return
	}
	if errors.Is(err, domain.ErrInventoryReturnTooLarge) {
		c.JSON(http.StatusConflict, gin.H{"error": "return quantity exceeds the outstanding quantity"})
		return
	}
	if errors.Is(err, domain.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "record not found"})
		return
	}
	if errors.Is(err, domain.ErrDuplicateKey) {
		c.JSON(http.StatusConflict, gin.H{"error": "an item with that asset tag or serial number already exists"})
		return
	}
	if errors.Is(err, domain.ErrInvalidTransition) {
		c.JSON(http.StatusConflict, gin.H{"error": "that status change is not allowed from the current state"})
		return
	}
	message := strings.ToLower(err.Error())
	if strings.Contains(message, "unique") || strings.Contains(message, "duplicate") {
		c.JSON(http.StatusConflict, gin.H{"error": "a record with that identifier already exists"})
		return
	}
	log.Printf("operations workspace request failed: %v", err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "operations workspace request failed"})
}

package usecase

import (
	"context"
	cryptorand "crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"ticket-system/internal/domain"
)

var ErrInvalidPlatformInput = errors.New("invalid operations workspace input")

type PlatformService struct {
	repository domain.PlatformRepository
	location   *time.Location
}

func NewPlatformService(repository domain.PlatformRepository, locations ...*time.Location) *PlatformService {
	location := time.Local
	if len(locations) > 0 && locations[0] != nil {
		location = locations[0]
	}
	return &PlatformService{repository: repository, location: location}
}

func (s *PlatformService) Services(ctx context.Context, includeInactive bool) ([]domain.ServiceCatalogItem, error) {
	return s.repository.ListServices(ctx, includeInactive)
}

func (s *PlatformService) SaveService(ctx context.Context, item domain.ServiceCatalogItem) (domain.ServiceCatalogItem, error) {
	item.Name = cleanField(item.Name)
	item.Category = cleanField(item.Category)
	item.Description = strings.TrimSpace(item.Description)
	item.Priority = strings.ToLower(strings.TrimSpace(item.Priority))
	if item.Priority == "" {
		item.Priority = "medium"
	}
	if item.Category == "" {
		item.Category = "General"
	}
	if item.Priority != "low" && item.Priority != "medium" && item.Priority != "high" && item.Priority != "urgent" {
		return domain.ServiceCatalogItem{}, ErrInvalidPlatformInput
	}
	if item.Name == "" || runeCount(item.Name) > 120 || runeCount(item.Category) > 80 || runeCount(item.Description) > 1000 {
		return domain.ServiceCatalogItem{}, ErrInvalidPlatformInput
	}
	return s.repository.SaveService(ctx, item)
}

func (s *PlatformService) Articles(ctx context.Context, search string, canSeeDrafts bool) ([]domain.KnowledgeArticle, error) {
	if runeCount(search) > 200 {
		search = string([]rune(search)[:200])
	}
	return s.repository.ListArticles(ctx, search, canSeeDrafts)
}

func (s *PlatformService) SaveArticle(ctx context.Context, item domain.KnowledgeArticle) (domain.KnowledgeArticle, error) {
	item.Title = cleanField(item.Title)
	item.Body = strings.TrimSpace(item.Body)
	item.Tags = strings.TrimSpace(item.Tags)
	if item.Title == "" || item.Body == "" || runeCount(item.Title) > 180 || runeCount(item.Body) > 30000 || runeCount(item.Tags) > 500 {
		return domain.KnowledgeArticle{}, ErrInvalidPlatformInput
	}
	return s.repository.SaveArticle(ctx, item)
}

func (s *PlatformService) Assets(ctx context.Context, search string) ([]domain.Asset, error) {
	if runeCount(search) > 200 {
		search = string([]rune(search)[:200])
	}
	return s.repository.ListAssets(ctx, search)
}

func (s *PlatformService) SaveAsset(ctx context.Context, item domain.Asset) (domain.Asset, error) {
	item.AssetTag = strings.ToUpper(cleanField(item.AssetTag))
	item.Name = cleanField(item.Name)
	item.Category = cleanField(item.Category)
	item.Manufacturer = cleanField(item.Manufacturer)
	item.Model = cleanField(item.Model)
	item.SerialNumber = cleanField(item.SerialNumber)
	item.AssignedEmployeeID = cleanField(item.AssignedEmployeeID)
	item.AssignedEmployeeName = cleanField(item.AssignedEmployeeName)
	item.Status = strings.ToLower(cleanField(item.Status))
	item.Notes = strings.TrimSpace(item.Notes)
	if item.Status == "" {
		item.Status = "in_stock"
	}
	switch item.Status {
	case "in_stock", "assigned", "maintenance", "retired", "lost":
	default:
		return domain.Asset{}, ErrInvalidPlatformInput
	}
	if item.AssetTag == "" || item.Name == "" || runeCount(item.AssetTag) > 60 || runeCount(item.Name) > 160 || runeCount(item.Category) > 100 || runeCount(item.Manufacturer) > 100 || runeCount(item.Model) > 100 || runeCount(item.SerialNumber) > 120 || runeCount(item.AssignedEmployeeID) > 80 || runeCount(item.AssignedEmployeeName) > 160 || runeCount(item.Notes) > 2000 {
		return domain.Asset{}, ErrInvalidPlatformInput
	}
	if item.Status == "assigned" && item.AssignedEmployeeName == "" {
		return domain.Asset{}, ErrInvalidPlatformInput
	}
	if item.Status != "assigned" {
		item.AssignedEmployeeID, item.AssignedEmployeeName = "", ""
	}
	return s.repository.SaveAsset(ctx, item)
}

var inventoryCategories = map[string]bool{
	"laptop": true, "keyboard": true, "mouse": true,
	"headphone": true, "webcam": true, "monitor": true,
	"pc": true, "ssd": true, "hdd": true, "other": true,
}

func (s *PlatformService) InventoryOverview(ctx context.Context, search, category string) (domain.InventoryOverview, error) {
	if runeCount(search) > 200 {
		search = string([]rune(search)[:200])
	}
	category = strings.ToLower(strings.TrimSpace(category))
	if category != "" && !inventoryCategories[category] {
		return domain.InventoryOverview{}, ErrInvalidPlatformInput
	}
	today := time.Now().In(s.location).Format("2006-01-02")
	return s.repository.InventoryOverview(ctx, search, category, today)
}

func (s *PlatformService) InventorySummary(ctx context.Context) (domain.InventorySummary, error) {
	today := time.Now().In(s.location).Format("2006-01-02")
	return s.repository.InventorySummary(ctx, today)
}

func (s *PlatformService) InventoryMovementHistory(ctx context.Context, query, category, movementType, fromDate, toDate string, limit, offset int) (domain.InventoryMovementPage, error) {
	query = strings.TrimSpace(query)
	if runeCount(query) > 200 {
		query = string([]rune(query)[:200])
	}
	category = strings.ToLower(strings.TrimSpace(category))
	if category != "" && !inventoryCategories[category] {
		return domain.InventoryMovementPage{}, ErrInvalidPlatformInput
	}
	movementType = strings.ToLower(strings.TrimSpace(movementType))
	switch movementType {
	case "", "stock_added", "issued", "receipt_confirmed", "returned", "archived", "details_updated", "transferred":
	default:
		return domain.InventoryMovementPage{}, ErrInvalidPlatformInput
	}
	filter := domain.InventoryMovementFilter{Query: query, Category: category, MovementType: movementType}
	if fromDate != "" {
		date, err := time.ParseInLocation("2006-01-02", fromDate, s.location)
		if err != nil {
			return domain.InventoryMovementPage{}, ErrInvalidPlatformInput
		}
		filter.From = &date
	}
	if toDate != "" {
		date, err := time.ParseInLocation("2006-01-02", toDate, s.location)
		if err != nil {
			return domain.InventoryMovementPage{}, ErrInvalidPlatformInput
		}
		until := date.AddDate(0, 0, 1)
		filter.Until = &until
	}
	if filter.From != nil && filter.Until != nil && !filter.From.Before(*filter.Until) {
		return domain.InventoryMovementPage{}, ErrInvalidPlatformInput
	}
	if limit <= 0 {
		limit = 25
	}
	if limit > 10000 {
		limit = 10000
	}
	if offset < 0 {
		offset = 0
	}
	if offset > 1000000 {
		offset = 1000000
	}
	filter.Limit, filter.Offset = limit, offset
	return s.repository.InventoryMovementHistory(ctx, filter)
}

func (s *PlatformService) CreateInventoryItem(ctx context.Context, item domain.InventoryItem, actor string) (domain.InventoryItem, error) {
	item, err := prepareInventoryItem(item)
	if err != nil {
		return domain.InventoryItem{}, err
	}
	if runeCount(actor) > 160 {
		actor = string([]rune(actor)[:160])
	}
	return s.repository.CreateInventoryItem(ctx, item, cleanField(actor))
}

func prepareInventoryItem(item domain.InventoryItem) (domain.InventoryItem, error) {
	item.Name = cleanField(item.Name)
	item.Category = strings.ToLower(cleanField(item.Category))
	item.Manufacturer = cleanField(item.Manufacturer)
	item.Model = cleanField(item.Model)
	item.SKU = strings.ToUpper(cleanField(item.SKU))
	item.Condition = strings.ToLower(strings.TrimSpace(item.Condition))
	if item.Condition == "" {
		item.Condition = "good"
	}
	item.Supplier = cleanField(item.Supplier)
	item.PurchaseDate = strings.TrimSpace(item.PurchaseDate)
	item.WarrantyExpiry = strings.TrimSpace(item.WarrantyExpiry)
	item.AssetTag = strings.ToUpper(cleanField(item.AssetTag))
	item.SerialNumber = strings.ToUpper(cleanField(item.SerialNumber))
	item.Notes = strings.TrimSpace(item.Notes)
	item.Active = true
	if !inventoryCategories[item.Category] || item.Name == "" || runeCount(item.Name) > 160 || runeCount(item.Category) > 40 || runeCount(item.Manufacturer) > 100 || runeCount(item.Model) > 100 || runeCount(item.SKU) > 60 || runeCount(item.Supplier) > 160 || runeCount(item.AssetTag) > 60 || runeCount(item.SerialNumber) > 120 || runeCount(item.Notes) > 2000 || !validInventoryDate(item.PurchaseDate) || !validInventoryDate(item.WarrantyExpiry) {
		return domain.InventoryItem{}, ErrInvalidPlatformInput
	}
	if item.PurchaseDate != "" && item.WarrantyExpiry != "" && item.WarrantyExpiry < item.PurchaseDate {
		return domain.InventoryItem{}, ErrInvalidPlatformInput
	}
	if item.TotalQuantity < 1 || item.TotalQuantity > 1000000 || item.MinimumStock < 0 || item.MinimumStock > 1000000 {
		return domain.InventoryItem{}, ErrInvalidPlatformInput
	}
	if domain.IsSerializedInventoryCategory(item.Category) {
		if item.AssetTag == "" || item.TotalQuantity != 1 {
			return domain.InventoryItem{}, ErrInvalidPlatformInput
		}
		item.IsSerialized = true
		if !validInventoryCondition(item.Condition) {
			return domain.InventoryItem{}, ErrInvalidPlatformInput
		}
		// Laptops and desktop PCs are tracked one tagged device at a time.
		item.MinimumStock = 0
	} else {
		item.IsSerialized = false
		item.Condition = "good"
		item.AssetTag = ""
		item.SerialNumber = ""
	}
	return item, nil
}

func (s *PlatformService) UpdateInventoryItem(ctx context.Context, item domain.InventoryItem, actor string) (domain.InventoryItem, error) {
	item.Name = cleanField(item.Name)
	item.Manufacturer = cleanField(item.Manufacturer)
	item.Model = cleanField(item.Model)
	item.SKU = strings.ToUpper(cleanField(item.SKU))
	item.Condition = strings.ToLower(strings.TrimSpace(item.Condition))
	if item.Condition != "" && !validInventoryCondition(item.Condition) {
		return domain.InventoryItem{}, ErrInvalidPlatformInput
	}
	item.Supplier = cleanField(item.Supplier)
	item.PurchaseDate = strings.TrimSpace(item.PurchaseDate)
	item.WarrantyExpiry = strings.TrimSpace(item.WarrantyExpiry)
	item.Notes = strings.TrimSpace(item.Notes)
	if item.ID == 0 || item.Name == "" || runeCount(item.Name) > 160 || runeCount(item.Manufacturer) > 100 || runeCount(item.Model) > 100 || runeCount(item.SKU) > 60 || runeCount(item.Supplier) > 160 || runeCount(item.Notes) > 2000 || !validInventoryDate(item.PurchaseDate) || !validInventoryDate(item.WarrantyExpiry) {
		return domain.InventoryItem{}, ErrInvalidPlatformInput
	}
	if item.PurchaseDate != "" && item.WarrantyExpiry != "" && item.WarrantyExpiry < item.PurchaseDate {
		return domain.InventoryItem{}, ErrInvalidPlatformInput
	}
	if runeCount(actor) > 160 {
		actor = string([]rune(actor)[:160])
	}
	return s.repository.UpdateInventoryItem(ctx, item, cleanField(actor))
}

func validInventoryCondition(condition string) bool {
	switch condition {
	case "good", "damaged", "repair":
		return true
	default:
		return false
	}
}

func validInventoryDate(value string) bool {
	if value == "" {
		return true
	}
	parsed, err := time.Parse("2006-01-02", value)
	return err == nil && parsed.Format("2006-01-02") == value
}

func (s *PlatformService) ArchiveInventoryItem(ctx context.Context, itemID uint, actor string) (domain.InventoryItem, error) {
	if itemID == 0 {
		return domain.InventoryItem{}, ErrInvalidPlatformInput
	}
	if runeCount(actor) > 160 {
		actor = string([]rune(actor)[:160])
	}
	return s.repository.ArchiveInventoryItem(ctx, itemID, cleanField(actor))
}

func (s *PlatformService) AddInventoryStock(ctx context.Context, itemID uint, quantity int, actor, notes string) (domain.InventoryItem, error) {
	if itemID == 0 || quantity < 1 || quantity > 1000000 || runeCount(notes) > 1000 {
		return domain.InventoryItem{}, ErrInvalidPlatformInput
	}
	if runeCount(actor) > 160 {
		actor = string([]rune(actor)[:160])
	}
	return s.repository.AddInventoryStock(ctx, itemID, quantity, cleanField(actor), strings.TrimSpace(notes))
}

func (s *PlatformService) IssueInventory(ctx context.Context, issue domain.InventoryIssue, actor string) (domain.InventoryIssue, error) {
	issue, err := s.prepareInventoryIssue(issue, actor, true)
	if err != nil {
		return domain.InventoryIssue{}, err
	}
	return s.repository.IssueInventory(ctx, issue, cleanField(actor))
}

func (s *PlatformService) RegisterAndIssueLaptop(ctx context.Context, item domain.InventoryItem, issue domain.InventoryIssue, actor string) (domain.InventoryIssue, error) {
	item.Category = "laptop"
	item.TotalQuantity = 1
	item.MinimumStock = 0
	if strings.TrimSpace(item.AssetTag) == "" {
		var tag [5]byte
		if _, err := cryptorand.Read(tag[:]); err != nil {
			return domain.InventoryIssue{}, fmt.Errorf("generate laptop asset tag: %w", err)
		}
		item.AssetTag = "LAP-Q-" + strings.ToUpper(hex.EncodeToString(tag[:]))
	}
	item, err := prepareInventoryItem(item)
	if err != nil || item.Category != "laptop" || item.Condition != "good" {
		return domain.InventoryIssue{}, ErrInvalidPlatformInput
	}
	issue.ItemID = 0
	issue.Quantity = 1
	issue, err = s.prepareInventoryIssue(issue, actor, false)
	if err != nil {
		return domain.InventoryIssue{}, err
	}
	if runeCount(actor) > 160 {
		actor = string([]rune(actor)[:160])
	}
	return s.repository.RegisterAndIssueLaptop(ctx, item, issue, cleanField(actor))
}

func (s *PlatformService) prepareInventoryIssue(issue domain.InventoryIssue, actor string, requireItemID bool) (domain.InventoryIssue, error) {
	issue.EmployeeName = cleanField(issue.EmployeeName)
	issue.EmployeeID = cleanField(issue.EmployeeID)
	issue.EmployeePhone = cleanField(issue.EmployeePhone)
	issue.Department = cleanField(issue.Department)
	issue.AssignmentType = strings.ToLower(strings.TrimSpace(issue.AssignmentType))
	issue.DueDate = strings.TrimSpace(issue.DueDate)
	issue.TicketNumber = strings.ToUpper(cleanField(issue.TicketNumber))
	issue.Notes = strings.TrimSpace(issue.Notes)
	if requireItemID && issue.ItemID == 0 || issue.EmployeeName == "" || issue.Quantity < 1 || issue.Quantity > 1000000 || runeCount(issue.EmployeeName) > 160 || runeCount(issue.EmployeeID) > 80 || runeCount(issue.EmployeePhone) > 80 || runeCount(issue.Department) > 120 || runeCount(issue.TicketNumber) > 40 || runeCount(issue.Notes) > 1000 || runeCount(actor) > 160 {
		return domain.InventoryIssue{}, ErrInvalidPlatformInput
	}
	if issue.AssignmentType != "temporary" && issue.AssignmentType != "permanent" {
		return domain.InventoryIssue{}, ErrInvalidPlatformInput
	}
	if issue.AssignmentType == "temporary" {
		if _, err := time.Parse("2006-01-02", issue.DueDate); err != nil || issue.DueDate < time.Now().In(s.location).Format("2006-01-02") {
			return domain.InventoryIssue{}, ErrInvalidPlatformInput
		}
	} else {
		issue.DueDate = ""
	}
	return issue, nil
}

func (s *PlatformService) ReturnInventory(ctx context.Context, issueID uint, quantity int, actor, notes string) (domain.InventoryIssue, error) {
	if issueID == 0 || quantity < 1 || quantity > 1000000 || runeCount(notes) > 1000 || runeCount(actor) > 160 {
		return domain.InventoryIssue{}, ErrInvalidPlatformInput
	}
	return s.repository.ReturnInventory(ctx, issueID, quantity, cleanField(actor), strings.TrimSpace(notes))
}

func (s *PlatformService) TransferInventory(ctx context.Context, issueID uint, recipient domain.InventoryIssue, actor string) (domain.InventoryIssue, error) {
	recipient.EmployeeName = cleanField(recipient.EmployeeName)
	recipient.EmployeeID = cleanField(recipient.EmployeeID)
	recipient.EmployeePhone = cleanField(recipient.EmployeePhone)
	recipient.Department = cleanField(recipient.Department)
	if issueID == 0 || recipient.EmployeeName == "" || runeCount(recipient.EmployeeName) > 160 || runeCount(recipient.EmployeeID) > 80 || runeCount(recipient.EmployeePhone) > 80 || runeCount(recipient.Department) > 120 || runeCount(actor) > 160 {
		return domain.InventoryIssue{}, ErrInvalidPlatformInput
	}
	return s.repository.TransferInventory(ctx, issueID, recipient, cleanField(actor))
}

func (s *PlatformService) Changes(ctx context.Context, status string) ([]domain.ChangeRequest, error) {
	status = strings.ToLower(strings.TrimSpace(status))
	if status != "" && !validChangeStatus(status) {
		return nil, ErrInvalidPlatformInput
	}
	return s.repository.ListChanges(ctx, status)
}

func (s *PlatformService) SaveChange(ctx context.Context, item domain.ChangeRequest, creating bool) (domain.ChangeRequest, error) {
	item.Title = cleanField(item.Title)
	item.Description = strings.TrimSpace(item.Description)
	item.RequestedBy = cleanField(item.RequestedBy)
	item.Owner = cleanField(item.Owner)
	item.Risk = strings.ToLower(cleanField(item.Risk))
	item.Status = strings.ToLower(cleanField(item.Status))
	if item.Risk == "" {
		item.Risk = "medium"
	}
	if creating {
		item.Status = "requested"
	}
	if item.Status == "" {
		item.Status = "requested"
	}
	if item.Title == "" || item.RequestedBy == "" || runeCount(item.Title) > 180 || runeCount(item.Description) > 5000 || runeCount(item.RequestedBy) > 160 || runeCount(item.Owner) > 160 {
		return domain.ChangeRequest{}, ErrInvalidPlatformInput
	}
	if item.Risk != "low" && item.Risk != "medium" && item.Risk != "high" {
		return domain.ChangeRequest{}, ErrInvalidPlatformInput
	}
	if !validChangeStatus(item.Status) {
		return domain.ChangeRequest{}, ErrInvalidPlatformInput
	}
	if item.WindowStart != nil && item.WindowEnd != nil && !item.WindowEnd.After(*item.WindowStart) {
		return domain.ChangeRequest{}, ErrInvalidPlatformInput
	}
	return s.repository.SaveChange(ctx, item)
}

func (s *PlatformService) SetChangeStatus(ctx context.Context, id uint, status string) (domain.ChangeRequest, error) {
	status = strings.ToLower(strings.TrimSpace(status))
	if !validChangeStatus(status) || status == "requested" {
		return domain.ChangeRequest{}, ErrInvalidPlatformInput
	}
	return s.repository.SetChangeStatus(ctx, id, status)
}

func (s *PlatformService) Incidents(ctx context.Context, recordType, status string) ([]domain.IncidentRecord, error) {
	recordType, status = strings.ToLower(strings.TrimSpace(recordType)), strings.ToLower(strings.TrimSpace(status))
	if recordType != "" && recordType != "incident" && recordType != "problem" {
		return nil, ErrInvalidPlatformInput
	}
	if status != "" && !validIncidentStatus(status) {
		return nil, ErrInvalidPlatformInput
	}
	return s.repository.ListIncidents(ctx, recordType, status)
}

func (s *PlatformService) SaveIncident(ctx context.Context, item domain.IncidentRecord, creating bool) (domain.IncidentRecord, error) {
	item.RecordType = strings.ToLower(cleanField(item.RecordType))
	item.Title = cleanField(item.Title)
	item.Description = strings.TrimSpace(item.Description)
	item.AffectedService = cleanField(item.AffectedService)
	item.Impact = strings.ToLower(cleanField(item.Impact))
	item.Owner = cleanField(item.Owner)
	item.RelatedTickets = strings.TrimSpace(item.RelatedTickets)
	item.RootCause = strings.TrimSpace(item.RootCause)
	item.Workaround = strings.TrimSpace(item.Workaround)
	if item.RecordType == "" {
		item.RecordType = "incident"
	}
	if item.Impact == "" {
		item.Impact = "single_user"
	}
	if creating {
		item.Status = "open"
	}
	if item.Status == "" {
		item.Status = "open"
	}
	if (item.RecordType != "incident" && item.RecordType != "problem") || !validIncidentStatus(item.Status) {
		return domain.IncidentRecord{}, ErrInvalidPlatformInput
	}
	switch item.Impact {
	case "single_user", "department", "organization", "critical_service":
	default:
		return domain.IncidentRecord{}, ErrInvalidPlatformInput
	}
	if item.Title == "" || runeCount(item.Title) > 180 || runeCount(item.Description) > 5000 || runeCount(item.AffectedService) > 120 || runeCount(item.Owner) > 160 || runeCount(item.RelatedTickets) > 1000 || runeCount(item.RootCause) > 4000 || runeCount(item.Workaround) > 4000 {
		return domain.IncidentRecord{}, ErrInvalidPlatformInput
	}
	return s.repository.SaveIncident(ctx, item)
}

func (s *PlatformService) SetIncidentStatus(ctx context.Context, id uint, status string) (domain.IncidentRecord, error) {
	status = strings.ToLower(strings.TrimSpace(status))
	if !validIncidentStatus(status) {
		return domain.IncidentRecord{}, ErrInvalidPlatformInput
	}
	return s.repository.SetIncidentStatus(ctx, id, status)
}

func (s *PlatformService) ClaimInboundEmail(ctx context.Context, messageID string) (bool, error) {
	if strings.TrimSpace(messageID) == "" || runeCount(messageID) > 320 {
		return false, ErrInvalidPlatformInput
	}
	return s.repository.ClaimInboundEmail(ctx, strings.TrimSpace(messageID))
}

func (s *PlatformService) InboundEmailStatus(ctx context.Context, messageID string) (string, bool, error) {
	return s.repository.InboundEmailStatus(ctx, strings.TrimSpace(messageID))
}

func (s *PlatformService) CompleteInboundEmail(ctx context.Context, messageID, ticketNumber string) error {
	return s.repository.CompleteInboundEmail(ctx, strings.TrimSpace(messageID), strings.TrimSpace(ticketNumber))
}

func (s *PlatformService) ReleaseInboundEmail(ctx context.Context, messageID string) error {
	return s.repository.ReleaseInboundEmail(ctx, strings.TrimSpace(messageID))
}

func validChangeStatus(status string) bool {
	switch status {
	case "requested", "approved", "rejected", "scheduled", "completed", "cancelled":
		return true
	default:
		return false
	}
}

func validIncidentStatus(status string) bool {
	switch status {
	case "open", "investigating", "identified", "monitoring", "resolved", "closed":
		return true
	default:
		return false
	}
}

func cleanField(value string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
}
func runeCount(value string) int { return utf8.RuneCountInString(value) }

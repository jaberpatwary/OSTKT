package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"ticket-system/internal/domain"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type inventoryItemRecord struct {
	ID                uint   `gorm:"primaryKey"`
	Name              string `gorm:"not null;index"`
	Category          string `gorm:"not null;index"`
	Manufacturer      string
	Model             string
	SKU               string  `gorm:"index"`
	Condition         string  `gorm:"not null;default:good;index"`
	Supplier          string  `gorm:"index"`
	PurchaseDate      string  `gorm:"index"`
	WarrantyExpiry    string  `gorm:"index"`
	AssetTag          *string `gorm:"uniqueIndex"`
	SerialNumber      *string `gorm:"uniqueIndex"`
	IsSerialized      bool    `gorm:"not null;default:false"`
	TotalQuantity     int     `gorm:"not null;default:0"`
	AvailableQuantity int     `gorm:"not null;default:0"`
	MinimumStock      int     `gorm:"not null;default:0"`
	Active            bool    `gorm:"not null;default:true;index"`
	Notes             string  `gorm:"type:text"`
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (inventoryItemRecord) TableName() string { return "inventory_items" }

type inventoryIssueRecord struct {
	ID                    uint   `gorm:"primaryKey"`
	ItemID                uint   `gorm:"not null;index"`
	ItemName              string `gorm:"not null"`
	Category              string `gorm:"not null;index"`
	AssetTag              string
	EmployeeID            string `gorm:"index"`
	EmployeeName          string `gorm:"not null;index"`
	EmployeePhone         string
	AutoTicketNumber      string `gorm:"index"`
	Department            string
	Quantity              int        `gorm:"not null"`
	ReturnedQuantity      int        `gorm:"not null;default:0"`
	AssignmentType        string     `gorm:"not null;index"`
	Status                string     `gorm:"not null;default:issued;index"`
	IssuedAt              time.Time  `gorm:"not null;index"`
	RecipientReceivedAt   *time.Time `gorm:"index"`
	RecipientReceivedBy   string     `gorm:"size:256"`
	RecipientReceivedName string     `gorm:"size:256"`
	RecipientNote         string     `gorm:"type:text"`
	DueDate               string     `gorm:"index"`
	ReturnedAt            *time.Time
	IssuedBy              string
	TicketNumber          string `gorm:"index"`
	Notes                 string `gorm:"type:text"`
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

func (inventoryIssueRecord) TableName() string { return "inventory_issues" }

type inventoryMovementRecord struct {
	ID               uint   `gorm:"primaryKey"`
	ItemID           uint   `gorm:"not null;index"`
	IssueID          uint   `gorm:"index"`
	ItemName         string `gorm:"not null"`
	Category         string `gorm:"not null;index"`
	MovementType     string `gorm:"not null;index"`
	Quantity         int    `gorm:"not null"`
	EmployeeName     string `gorm:"index"`
	EmployeeID       string `gorm:"index"`
	Department       string
	EmployeePhone    string
	AutoTicketNumber string `gorm:"index"`
	AssignmentType   string
	ActorName        string
	Notes            string    `gorm:"type:text"`
	CreatedAt        time.Time `gorm:"index"`
}

func (inventoryMovementRecord) TableName() string { return "inventory_movements" }

func (r *PlatformRepository) InventoryOverview(ctx context.Context, search, category, today string) (domain.InventoryOverview, error) {
	db := r.db.WithContext(ctx)
	search = strings.TrimSpace(strings.ToLower(search))
	itemQuery := db.Model(&inventoryItemRecord{}).Where("active = ?", true)
	if category = strings.TrimSpace(strings.ToLower(category)); category != "" {
		itemQuery = itemQuery.Where("category = ?", category)
	}
	if search != "" {
		like := "%" + search + "%"
		itemQuery = itemQuery.Where("(LOWER(name) LIKE ? OR LOWER(category) LIKE ? OR LOWER(manufacturer) LIKE ? OR LOWER(model) LIKE ? OR LOWER(sku) LIKE ? OR LOWER(COALESCE(asset_tag, '')) LIKE ? OR LOWER(COALESCE(serial_number, '')) LIKE ?)", like, like, like, like, like, like, like)
	}
	var itemRows []inventoryItemRecord
	if err := itemQuery.Order("category ASC, name ASC, model ASC, id ASC").Limit(1000).Find(&itemRows).Error; err != nil {
		return domain.InventoryOverview{}, err
	}

	issueQuery := db.Model(&inventoryIssueRecord{}).Where("status IN ?", []string{"issued", "partially_returned"})
	if category != "" {
		issueQuery = issueQuery.Where("category = ?", category)
	}
	if search != "" {
		like := "%" + search + "%"
		issueQuery = issueQuery.Where("(LOWER(item_name) LIKE ? OR LOWER(employee_name) LIKE ? OR LOWER(employee_id) LIKE ? OR LOWER(ticket_number) LIKE ? OR LOWER(asset_tag) LIKE ?)", like, like, like, like, like)
	}
	var issueRows []inventoryIssueRecord
	if err := issueQuery.Order("issued_at DESC, id DESC").Limit(1000).Find(&issueRows).Error; err != nil {
		return domain.InventoryOverview{}, err
	}
	var movementRows []inventoryMovementRecord
	if err := db.Model(&inventoryMovementRecord{}).Order("created_at DESC, id DESC").Limit(30).Find(&movementRows).Error; err != nil {
		return domain.InventoryOverview{}, err
	}

	summary, err := r.InventorySummary(ctx, today)
	if err != nil {
		return domain.InventoryOverview{}, err
	}

	result := domain.InventoryOverview{
		Items:     make([]domain.InventoryItem, 0, len(itemRows)),
		Issues:    make([]domain.InventoryIssue, 0, len(issueRows)),
		Movements: make([]domain.InventoryMovement, 0, len(movementRows)),
		Summary:   summary,
	}
	for _, row := range itemRows {
		result.Items = append(result.Items, inventoryItemFromRecord(row))
	}
	for _, row := range issueRows {
		result.Issues = append(result.Issues, inventoryIssueFromRecord(row))
	}
	for _, row := range movementRows {
		result.Movements = append(result.Movements, domain.InventoryMovement{ID: row.ID, ItemID: row.ItemID, IssueID: row.IssueID, ItemName: row.ItemName, Category: row.Category, MovementType: row.MovementType, Quantity: row.Quantity, EmployeeName: row.EmployeeName, EmployeeID: row.EmployeeID, Department: row.Department, EmployeePhone: row.EmployeePhone, AutoTicketNumber: row.AutoTicketNumber, AssignmentType: row.AssignmentType, ActorName: row.ActorName, Notes: row.Notes, CreatedAt: row.CreatedAt})
	}
	return result, nil
}

func (r *PlatformRepository) InventoryMovementHistory(ctx context.Context, filter domain.InventoryMovementFilter) (domain.InventoryMovementPage, error) {
	query := r.db.WithContext(ctx).Model(&inventoryMovementRecord{})
	if filter.Query != "" {
		like := "%" + strings.ToLower(strings.TrimSpace(filter.Query)) + "%"
		query = query.Where("(LOWER(item_name) LIKE ? OR LOWER(employee_name) LIKE ? OR LOWER(employee_id) LIKE ? OR LOWER(employee_phone) LIKE ? OR LOWER(department) LIKE ? OR LOWER(actor_name) LIKE ? OR LOWER(notes) LIKE ? OR LOWER(auto_ticket_number) LIKE ? OR CAST(issue_id AS TEXT) LIKE ?)", like, like, like, like, like, like, like, like, like)
	}
	if filter.MovementType != "" {
		query = query.Where("movement_type = ?", filter.MovementType)
	}
	if filter.Category != "" {
		query = query.Where("category = ?", filter.Category)
	}
	if filter.From != nil {
		query = query.Where("created_at >= ?", filter.From.UTC())
	}
	if filter.Until != nil {
		query = query.Where("created_at < ?", filter.Until.UTC())
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return domain.InventoryMovementPage{}, err
	}
	var rows []inventoryMovementRecord
	if err := query.Order("created_at DESC, id DESC").Limit(filter.Limit).Offset(filter.Offset).Find(&rows).Error; err != nil {
		return domain.InventoryMovementPage{}, err
	}
	page := domain.InventoryMovementPage{Movements: make([]domain.InventoryMovement, 0, len(rows)), Total: total, Limit: filter.Limit, Offset: filter.Offset}
	for _, row := range rows {
		page.Movements = append(page.Movements, domain.InventoryMovement{ID: row.ID, ItemID: row.ItemID, IssueID: row.IssueID, ItemName: row.ItemName, Category: row.Category, MovementType: row.MovementType, Quantity: row.Quantity, EmployeeName: row.EmployeeName, EmployeeID: row.EmployeeID, Department: row.Department, EmployeePhone: row.EmployeePhone, AutoTicketNumber: row.AutoTicketNumber, AssignmentType: row.AssignmentType, ActorName: row.ActorName, Notes: row.Notes, CreatedAt: row.CreatedAt})
	}
	return page, nil
}

func (r *PlatformRepository) InventorySummary(ctx context.Context, today string) (domain.InventorySummary, error) {
	db := r.db.WithContext(ctx)
	var summary domain.InventorySummary
	if err := db.Model(&inventoryItemRecord{}).Where("active = ?", true).Select("COALESCE(SUM(total_quantity), 0) AS total_units, COALESCE(SUM(CASE WHEN is_serialized = false OR condition = 'good' THEN available_quantity ELSE 0 END), 0) AS available_units, COALESCE(SUM(CASE WHEN minimum_stock > 0 AND available_quantity <= minimum_stock THEN 1 ELSE 0 END), 0) AS low_stock_items").Scan(&summary).Error; err != nil {
		return domain.InventorySummary{}, err
	}
	if err := db.Model(&inventoryIssueRecord{}).Where("status IN ?", []string{"issued", "partially_returned"}).Select("COALESCE(SUM(quantity - returned_quantity), 0)").Scan(&summary.IssuedUnits).Error; err != nil {
		return domain.InventorySummary{}, err
	}
	if err := db.Model(&inventoryIssueRecord{}).Where("status IN ?", []string{"issued", "partially_returned"}).Count(&summary.ActiveAllocations).Error; err != nil {
		return domain.InventorySummary{}, err
	}
	if today != "" {
		if err := db.Model(&inventoryIssueRecord{}).Where("status IN ? AND assignment_type = ? AND due_date <> '' AND due_date < ?", []string{"issued", "partially_returned"}, "temporary", today).Count(&summary.OverdueLoans).Error; err != nil {
			return domain.InventorySummary{}, err
		}
		if current, err := time.Parse("2006-01-02", today); err == nil {
			todayLocal := current.Format("2006-01-02")
			until := current.AddDate(0, 0, 30).Format("2006-01-02")
			if err := db.Model(&inventoryItemRecord{}).Where("active = ? AND warranty_expiry <> '' AND warranty_expiry < ?", true, todayLocal).Count(&summary.WarrantyExpired).Error; err != nil {
				return domain.InventorySummary{}, err
			}
			if err := db.Model(&inventoryItemRecord{}).Where("active = ? AND warranty_expiry >= ? AND warranty_expiry <= ?", true, todayLocal, until).Count(&summary.WarrantyExpiring).Error; err != nil {
				return domain.InventorySummary{}, err
			}
		}
	}
	return summary, nil
}

func (r *PlatformRepository) CreateInventoryItem(ctx context.Context, item domain.InventoryItem, actor string) (domain.InventoryItem, error) {
	var created inventoryItemRecord
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		row := inventoryItemRecord{Name: item.Name, Category: item.Category, Manufacturer: item.Manufacturer, Model: item.Model, SKU: item.SKU, Condition: item.Condition, Supplier: item.Supplier, PurchaseDate: item.PurchaseDate, WarrantyExpiry: item.WarrantyExpiry, AssetTag: optionalInventoryString(item.AssetTag), SerialNumber: optionalInventoryString(item.SerialNumber), IsSerialized: item.IsSerialized, TotalQuantity: item.TotalQuantity, AvailableQuantity: item.TotalQuantity, MinimumStock: item.MinimumStock, Active: true, Notes: item.Notes}
		if err := tx.Create(&row).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) || isDuplicate(err) {
				return domain.ErrDuplicateKey
			}
			return err
		}
		created = row
		return tx.Create(&inventoryMovementRecord{ItemID: row.ID, ItemName: row.Name, Category: row.Category, MovementType: "stock_added", Quantity: row.TotalQuantity, ActorName: actor, Notes: "Initial stock", CreatedAt: time.Now().UTC()}).Error
	})
	if err != nil {
		return domain.InventoryItem{}, err
	}
	return inventoryItemFromRecord(created), nil
}

func (r *PlatformRepository) UpdateInventoryItem(ctx context.Context, item domain.InventoryItem, actor string) (domain.InventoryItem, error) {
	var saved inventoryItemRecord
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row inventoryItemRecord
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&row, item.ID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrNotFound
			}
			return err
		}
		if !row.Active {
			return domain.ErrNotFound
		}
		updates := map[string]any{
			"name": item.Name, "manufacturer": item.Manufacturer, "model": item.Model,
			"sku": item.SKU, "supplier": item.Supplier, "purchase_date": item.PurchaseDate,
			"warranty_expiry": item.WarrantyExpiry, "notes": item.Notes,
		}
		if row.IsSerialized && item.Condition != "" {
			updates["condition"] = item.Condition
		}
		if err := tx.Model(&row).Updates(updates).Error; err != nil {
			return err
		}
		row.Name, row.Manufacturer, row.Model, row.SKU = item.Name, item.Manufacturer, item.Model, item.SKU
		row.Supplier, row.PurchaseDate, row.WarrantyExpiry, row.Notes = item.Supplier, item.PurchaseDate, item.WarrantyExpiry, item.Notes
		if row.IsSerialized && item.Condition != "" {
			row.Condition = item.Condition
		}
		saved = row
		return tx.Create(&inventoryMovementRecord{ItemID: row.ID, ItemName: row.Name, Category: row.Category, MovementType: "details_updated", ActorName: actor, Notes: "Equipment details updated", CreatedAt: time.Now().UTC()}).Error
	})
	if err != nil {
		return domain.InventoryItem{}, err
	}
	return inventoryItemFromRecord(saved), nil
}

func (r *PlatformRepository) ArchiveInventoryItem(ctx context.Context, itemID uint, actor string) (domain.InventoryItem, error) {
	var item inventoryItemRecord
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&item, itemID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrNotFound
			}
			return err
		}
		if !item.Active {
			return domain.ErrNotFound
		}
		if item.AvailableQuantity != item.TotalQuantity {
			return domain.ErrInventoryAssigned
		}
		if err := tx.Model(&item).Update("active", false).Error; err != nil {
			return err
		}
		item.Active = false
		return tx.Create(&inventoryMovementRecord{
			ItemID:       item.ID,
			ItemName:     item.Name,
			Category:     item.Category,
			MovementType: "archived",
			Quantity:     item.TotalQuantity,
			ActorName:    actor,
			Notes:        "Equipment removed from active inventory; history retained",
			CreatedAt:    time.Now().UTC(),
		}).Error
	})
	if err != nil {
		return domain.InventoryItem{}, err
	}
	return inventoryItemFromRecord(item), nil
}

func (r *PlatformRepository) AddInventoryStock(ctx context.Context, itemID uint, quantity int, actor, notes string) (domain.InventoryItem, error) {
	var item inventoryItemRecord
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&item, itemID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrNotFound
			}
			return err
		}
		if !item.Active {
			return domain.ErrInvalidTransition
		}
		if item.IsSerialized {
			return domain.ErrInvalidTransition
		}
		item.TotalQuantity += quantity
		item.AvailableQuantity += quantity
		if err := tx.Model(&item).Updates(map[string]any{"total_quantity": item.TotalQuantity, "available_quantity": item.AvailableQuantity}).Error; err != nil {
			return err
		}
		return tx.Create(&inventoryMovementRecord{ItemID: item.ID, ItemName: item.Name, Category: item.Category, MovementType: "stock_added", Quantity: quantity, ActorName: actor, Notes: notes, CreatedAt: time.Now().UTC()}).Error
	})
	if err != nil {
		return domain.InventoryItem{}, err
	}
	return inventoryItemFromRecord(item), nil
}

func (r *PlatformRepository) IssueInventory(ctx context.Context, issue domain.InventoryIssue, actor string) (domain.InventoryIssue, error) {
	var saved inventoryIssueRecord
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var item inventoryItemRecord
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&item, issue.ItemID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrNotFound
			}
			return err
		}
		if !item.Active {
			return domain.ErrNotFound
		}
		if item.AvailableQuantity < issue.Quantity {
			return domain.ErrInventoryUnavailable
		}
		if item.IsSerialized && item.Condition != "good" {
			return domain.ErrInventoryUnavailable
		}
		if item.IsSerialized && issue.Quantity != 1 {
			return domain.ErrInvalidTransition
		}
		item.AvailableQuantity -= issue.Quantity
		if err := tx.Model(&item).Update("available_quantity", item.AvailableQuantity).Error; err != nil {
			return err
		}
		row := inventoryIssueRecord{ItemID: item.ID, ItemName: item.Name, Category: item.Category, AssetTag: inventoryString(item.AssetTag), EmployeeID: issue.EmployeeID, EmployeeName: issue.EmployeeName, EmployeePhone: issue.EmployeePhone, Department: issue.Department, Quantity: issue.Quantity, AssignmentType: issue.AssignmentType, Status: "issued", IssuedAt: time.Now().UTC(), DueDate: issue.DueDate, IssuedBy: actor, TicketNumber: issue.TicketNumber, Notes: issue.Notes}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		autoTicketNumber, err := createInventoryHandoverTicketTx(tx, row, actor, "issued")
		if err != nil {
			return err
		}
		row.AutoTicketNumber = autoTicketNumber
		if err := tx.Model(&row).Update("auto_ticket_number", autoTicketNumber).Error; err != nil {
			return err
		}
		saved = row
		return tx.Create(&inventoryMovementRecord{ItemID: item.ID, IssueID: row.ID, ItemName: item.Name, Category: item.Category, MovementType: "issued", Quantity: issue.Quantity, EmployeeName: issue.EmployeeName, EmployeeID: issue.EmployeeID, Department: issue.Department, EmployeePhone: issue.EmployeePhone, AutoTicketNumber: autoTicketNumber, AssignmentType: issue.AssignmentType, ActorName: actor, Notes: inventoryIssueNote(issue), CreatedAt: row.IssuedAt}).Error
	})
	if err != nil {
		return domain.InventoryIssue{}, err
	}
	return inventoryIssueFromRecord(saved), nil
}

func (r *PlatformRepository) RegisterAndIssueLaptop(ctx context.Context, item domain.InventoryItem, issue domain.InventoryIssue, actor string) (domain.InventoryIssue, error) {
	var saved inventoryIssueRecord
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		itemRow := inventoryItemRecord{
			Name: item.Name, Category: "laptop", Manufacturer: item.Manufacturer, Model: item.Model,
			SKU: item.SKU, Condition: "good", Supplier: item.Supplier, PurchaseDate: item.PurchaseDate,
			WarrantyExpiry: item.WarrantyExpiry, AssetTag: optionalInventoryString(item.AssetTag),
			SerialNumber: optionalInventoryString(item.SerialNumber), IsSerialized: true,
			TotalQuantity: 1, AvailableQuantity: 1, MinimumStock: 0, Active: true, Notes: item.Notes,
		}
		if err := tx.Create(&itemRow).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) || isDuplicate(err) {
				return domain.ErrDuplicateKey
			}
			return err
		}
		now := time.Now().UTC()
		if err := tx.Create(&inventoryMovementRecord{
			ItemID: itemRow.ID, ItemName: itemRow.Name, Category: itemRow.Category,
			MovementType: "stock_added", Quantity: 1, ActorName: actor,
			Notes: "Laptop registered and issued in one step", CreatedAt: now,
		}).Error; err != nil {
			return err
		}
		itemRow.AvailableQuantity = 0
		if err := tx.Model(&itemRow).Update("available_quantity", 0).Error; err != nil {
			return err
		}
		issueRow := inventoryIssueRecord{
			ItemID: itemRow.ID, ItemName: itemRow.Name, Category: itemRow.Category,
			AssetTag: inventoryString(itemRow.AssetTag), EmployeeID: issue.EmployeeID,
			EmployeeName: issue.EmployeeName, EmployeePhone: issue.EmployeePhone, Department: issue.Department, Quantity: 1,
			AssignmentType: issue.AssignmentType, Status: "issued", IssuedAt: now,
			DueDate: issue.DueDate, IssuedBy: actor, TicketNumber: issue.TicketNumber, Notes: issue.Notes,
		}
		if err := tx.Create(&issueRow).Error; err != nil {
			return err
		}
		autoTicketNumber, err := createInventoryHandoverTicketTx(tx, issueRow, actor, "issued")
		if err != nil {
			return err
		}
		issueRow.AutoTicketNumber = autoTicketNumber
		if err := tx.Model(&issueRow).Update("auto_ticket_number", autoTicketNumber).Error; err != nil {
			return err
		}
		saved = issueRow
		return tx.Create(&inventoryMovementRecord{
			ItemID: itemRow.ID, IssueID: issueRow.ID, ItemName: itemRow.Name, Category: itemRow.Category,
			MovementType: "issued", Quantity: 1, EmployeeName: issue.EmployeeName,
			EmployeeID: issue.EmployeeID, Department: issue.Department, EmployeePhone: issue.EmployeePhone, AssignmentType: issue.AssignmentType,
			AutoTicketNumber: autoTicketNumber, ActorName: actor, Notes: inventoryIssueNote(issue), CreatedAt: now,
		}).Error
	})
	if err != nil {
		return domain.InventoryIssue{}, err
	}
	return inventoryIssueFromRecord(saved), nil
}

func (r *PlatformRepository) TransferInventory(ctx context.Context, issueID uint, recipient domain.InventoryIssue, actor string) (domain.InventoryIssue, error) {
	var saved inventoryIssueRecord
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var issue inventoryIssueRecord
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&issue, issueID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrNotFound
			}
			return err
		}
		if issue.Status != "issued" && issue.Status != "partially_returned" {
			return domain.ErrInventoryIssueClosed
		}
		previousName := issue.EmployeeName
		issue.EmployeeName, issue.EmployeeID, issue.Department, issue.EmployeePhone = recipient.EmployeeName, recipient.EmployeeID, recipient.Department, recipient.EmployeePhone
		issue.IssuedBy = actor
		autoTicketNumber, err := createInventoryHandoverTicketTx(tx, issue, actor, "transferred")
		if err != nil {
			return err
		}
		issue.AutoTicketNumber = autoTicketNumber
		updates := map[string]any{"employee_name": issue.EmployeeName, "employee_id": issue.EmployeeID, "department": issue.Department, "employee_phone": issue.EmployeePhone, "auto_ticket_number": autoTicketNumber, "issued_by": issue.IssuedBy}
		if issue.Category == "laptop" {
			issue.RecipientReceivedAt = nil
			issue.RecipientReceivedBy = ""
			issue.RecipientReceivedName = ""
			issue.RecipientNote = ""
			updates["recipient_received_at"] = nil
			updates["recipient_received_by"] = ""
			updates["recipient_received_name"] = ""
			updates["recipient_note"] = ""
		}
		if err := tx.Model(&issue).Updates(updates).Error; err != nil {
			return err
		}
		saved = issue
		return tx.Create(&inventoryMovementRecord{
			ItemID: issue.ItemID, IssueID: issue.ID, ItemName: issue.ItemName, Category: issue.Category,
			MovementType: "transferred", Quantity: issue.Quantity - issue.ReturnedQuantity,
			EmployeeName: issue.EmployeeName, EmployeeID: issue.EmployeeID, Department: issue.Department, EmployeePhone: issue.EmployeePhone,
			AutoTicketNumber: autoTicketNumber, AssignmentType: issue.AssignmentType, ActorName: actor, Notes: "Transferred from " + previousName,
			CreatedAt: time.Now().UTC(),
		}).Error
	})
	if err != nil {
		return domain.InventoryIssue{}, err
	}
	return inventoryIssueFromRecord(saved), nil
}

func createInventoryHandoverTicketTx(tx *gorm.DB, issue inventoryIssueRecord, actor, action string) (string, error) {
	var counter ticketNumberCounter
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&counter, 1).Error; err != nil {
		return "", err
	}
	counter.LastValue++
	if err := tx.Model(&counter).Update("last_value", counter.LastValue).Error; err != nil {
		return "", err
	}
	number := fmt.Sprintf("TKT-%06d", counter.LastValue)
	now := time.Now().UTC()
	ticket := ticketRecord{
		TicketNumber: number, EmployeeName: issue.EmployeeName, EmployeeID: issue.EmployeeID,
		Department: issue.Department, Problem: inventoryHandoverTicketProblem(action), AssetTag: issue.AssetTag, CreatedBy: actor,
		Priority: "low", SLADueAt: now.Add(72 * time.Hour), Phone: issue.EmployeePhone,
		Status: domain.StatusDone, CreatedAt: now, UpdatedAt: now,
	}
	if err := tx.Create(&ticket).Error; err != nil {
		return "", err
	}
	return number, nil
}

func inventoryHandoverTicketProblem(action string) string {
	if action == "transferred" {
		return "Equipment transfer recorded."
	}
	if action == "received" {
		return "Equipment receipt confirmed."
	}
	if action == "returned" {
		return "Equipment return received."
	}
	return "Equipment handover completed."
}

func (r *PlatformRepository) ReturnInventory(ctx context.Context, issueID uint, quantity int, actor, notes string) (domain.InventoryIssue, error) {
	var saved inventoryIssueRecord
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var issue inventoryIssueRecord
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&issue, issueID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrNotFound
			}
			return err
		}
		if issue.Status == "returned" {
			return domain.ErrInventoryIssueClosed
		}
		outstanding := issue.Quantity - issue.ReturnedQuantity
		if quantity > outstanding {
			return domain.ErrInventoryReturnTooLarge
		}
		var item inventoryItemRecord
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&item, issue.ItemID).Error; err != nil {
			return err
		}
		item.AvailableQuantity += quantity
		if err := tx.Model(&item).Update("available_quantity", item.AvailableQuantity).Error; err != nil {
			return err
		}
		issue.ReturnedQuantity += quantity
		if issue.ReturnedQuantity == issue.Quantity {
			now := time.Now().UTC()
			issue.Status = "returned"
			issue.ReturnedAt = &now
		} else {
			issue.Status = "partially_returned"
		}
		returnEvent := issue
		returnEvent.Quantity = quantity
		autoTicketNumber, err := createInventoryHandoverTicketTx(tx, returnEvent, actor, "returned")
		if err != nil {
			return err
		}
		issue.AutoTicketNumber = autoTicketNumber
		if err := tx.Model(&issue).Updates(map[string]any{"returned_quantity": issue.ReturnedQuantity, "status": issue.Status, "returned_at": issue.ReturnedAt, "auto_ticket_number": autoTicketNumber}).Error; err != nil {
			return err
		}
		saved = issue
		return tx.Create(&inventoryMovementRecord{ItemID: item.ID, IssueID: issue.ID, ItemName: item.Name, Category: item.Category, MovementType: "returned", Quantity: quantity, EmployeeName: issue.EmployeeName, EmployeeID: issue.EmployeeID, Department: issue.Department, EmployeePhone: issue.EmployeePhone, AutoTicketNumber: autoTicketNumber, AssignmentType: issue.AssignmentType, ActorName: actor, Notes: notes, CreatedAt: time.Now().UTC()}).Error
	})
	if err != nil {
		return domain.InventoryIssue{}, err
	}
	return inventoryIssueFromRecord(saved), nil
}

func inventoryItemFromRecord(row inventoryItemRecord) domain.InventoryItem {
	return domain.InventoryItem{ID: row.ID, Name: row.Name, Category: row.Category, Manufacturer: row.Manufacturer, Model: row.Model, SKU: row.SKU, Condition: row.Condition, Supplier: row.Supplier, PurchaseDate: row.PurchaseDate, WarrantyExpiry: row.WarrantyExpiry, AssetTag: inventoryString(row.AssetTag), SerialNumber: inventoryString(row.SerialNumber), IsSerialized: row.IsSerialized, TotalQuantity: row.TotalQuantity, AvailableQuantity: row.AvailableQuantity, MinimumStock: row.MinimumStock, Active: row.Active, Notes: row.Notes, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
}

func inventoryIssueFromRecord(row inventoryIssueRecord) domain.InventoryIssue {
	return domain.InventoryIssue{ID: row.ID, ItemID: row.ItemID, ItemName: row.ItemName, Category: row.Category, AssetTag: row.AssetTag, EmployeeID: row.EmployeeID, EmployeeName: row.EmployeeName, EmployeePhone: row.EmployeePhone, AutoTicketNumber: row.AutoTicketNumber, Department: row.Department, Quantity: row.Quantity, ReturnedQuantity: row.ReturnedQuantity, AssignmentType: row.AssignmentType, Status: row.Status, IssuedAt: row.IssuedAt, RecipientReceivedAt: row.RecipientReceivedAt, RecipientReceivedBy: row.RecipientReceivedBy, RecipientReceivedName: row.RecipientReceivedName, RecipientNote: row.RecipientNote, DueDate: row.DueDate, ReturnedAt: row.ReturnedAt, IssuedBy: row.IssuedBy, TicketNumber: row.TicketNumber, Notes: row.Notes}
}

func optionalInventoryString(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}

func inventoryString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func inventoryIssueNote(issue domain.InventoryIssue) string {
	parts := make([]string, 0, 2)
	if issue.TicketNumber != "" {
		parts = append(parts, "Ticket "+issue.TicketNumber)
	}
	if issue.Notes != "" {
		parts = append(parts, issue.Notes)
	}
	return strings.Join(parts, " · ")
}

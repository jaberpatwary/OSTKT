package domain

import (
	"context"
	"errors"
	"time"
)

type ServiceCatalogItem struct {
	ID          uint      `json:"id"`
	Name        string    `json:"name"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	Priority    string    `json:"priority"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type KnowledgeArticle struct {
	ID        uint      `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Tags      string    `json:"tags"`
	Published bool      `json:"published"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Asset struct {
	ID                   uint      `json:"id"`
	AssetTag             string    `json:"asset_tag"`
	Name                 string    `json:"name"`
	Category             string    `json:"category"`
	Manufacturer         string    `json:"manufacturer"`
	Model                string    `json:"model"`
	SerialNumber         string    `json:"serial_number"`
	AssignedEmployeeID   string    `json:"assigned_employee_id"`
	AssignedEmployeeName string    `json:"assigned_employee_name"`
	Status               string    `json:"status"`
	Notes                string    `json:"notes"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// InventoryItem is a stock line for peripherals, or a single uniquely tagged
// device when IsSerialized is true (for example, an individual laptop).
type InventoryItem struct {
	ID                uint      `json:"id"`
	Name              string    `json:"name"`
	Category          string    `json:"category"`
	Manufacturer      string    `json:"manufacturer"`
	Model             string    `json:"model"`
	SKU               string    `json:"sku"`
	Condition         string    `json:"condition"`
	Supplier          string    `json:"supplier"`
	PurchaseDate      string    `json:"purchase_date"`
	WarrantyExpiry    string    `json:"warranty_expiry"`
	AssetTag          string    `json:"asset_tag"`
	SerialNumber      string    `json:"serial_number"`
	IsSerialized      bool      `json:"is_serialized"`
	TotalQuantity     int       `json:"total_quantity"`
	AvailableQuantity int       `json:"available_quantity"`
	MinimumStock      int       `json:"minimum_stock"`
	Active            bool      `json:"active"`
	Notes             string    `json:"notes"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// IsSerializedInventoryCategory identifies equipment that must be registered
// and assigned one tagged device at a time.
func IsSerializedInventoryCategory(category string) bool {
	return category == "laptop" || category == "pc"
}

type InventoryIssue struct {
	ID                    uint       `json:"id"`
	ItemID                uint       `json:"item_id"`
	ItemName              string     `json:"item_name"`
	Category              string     `json:"category"`
	AssetTag              string     `json:"asset_tag"`
	EmployeeID            string     `json:"employee_id"`
	EmployeeName          string     `json:"employee_name"`
	EmployeePhone         string     `json:"employee_phone"`
	AutoTicketNumber      string     `json:"auto_ticket_number"`
	Department            string     `json:"department"`
	Quantity              int        `json:"quantity"`
	ReturnedQuantity      int        `json:"returned_quantity"`
	AssignmentType        string     `json:"assignment_type"`
	Status                string     `json:"status"`
	IssuedAt              time.Time  `json:"issued_at"`
	RecipientReceivedAt   *time.Time `json:"recipient_received_at,omitempty"`
	RecipientReceivedBy   string     `json:"recipient_received_by,omitempty"`
	RecipientReceivedName string     `json:"recipient_received_name,omitempty"`
	RecipientNote         string     `json:"recipient_note,omitempty"`
	DueDate               string     `json:"due_date"`
	ReturnedAt            *time.Time `json:"returned_at,omitempty"`
	IssuedBy              string     `json:"issued_by"`
	TicketNumber          string     `json:"ticket_number"`
	Notes                 string     `json:"notes"`
}

type InventoryMovement struct {
	ID               uint      `json:"id"`
	ItemID           uint      `json:"item_id"`
	IssueID          uint      `json:"issue_id,omitempty"`
	ItemName         string    `json:"item_name"`
	Category         string    `json:"category"`
	MovementType     string    `json:"movement_type"`
	Quantity         int       `json:"quantity"`
	EmployeeName     string    `json:"employee_name"`
	EmployeeID       string    `json:"employee_id"`
	Department       string    `json:"department"`
	EmployeePhone    string    `json:"employee_phone"`
	AutoTicketNumber string    `json:"auto_ticket_number"`
	AssignmentType   string    `json:"assignment_type"`
	ActorName        string    `json:"actor_name"`
	Notes            string    `json:"notes"`
	CreatedAt        time.Time `json:"created_at"`
}

type InventoryMovementFilter struct {
	Query        string
	Category     string
	MovementType string
	From         *time.Time
	Until        *time.Time
	Limit        int
	Offset       int
}

type InventoryMovementPage struct {
	Movements []InventoryMovement `json:"movements"`
	Total     int64               `json:"total"`
	Limit     int                 `json:"limit"`
	Offset    int                 `json:"offset"`
}

type InventorySummary struct {
	TotalUnits        int64 `json:"total_units"`
	AvailableUnits    int64 `json:"available_units"`
	IssuedUnits       int64 `json:"issued_units"`
	LowStockItems     int64 `json:"low_stock_items"`
	OverdueLoans      int64 `json:"overdue_loans"`
	ActiveAllocations int64 `json:"active_allocations"`
	WarrantyExpired   int64 `json:"warranty_expired"`
	WarrantyExpiring  int64 `json:"warranty_expiring_30_days"`
}

type InventoryOverview struct {
	Items     []InventoryItem     `json:"items"`
	Issues    []InventoryIssue    `json:"issues"`
	Movements []InventoryMovement `json:"movements"`
	Summary   InventorySummary    `json:"summary"`
}

var (
	ErrInventoryUnavailable    = errors.New("requested inventory quantity is unavailable")
	ErrInventoryAssigned       = errors.New("inventory equipment still has active assignments")
	ErrInventoryIssueClosed    = errors.New("inventory issue is already fully returned")
	ErrInventoryReturnTooLarge = errors.New("return quantity exceeds the outstanding quantity")
)

type ChangeRequest struct {
	ID          uint       `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	RequestedBy string     `json:"requested_by"`
	Owner       string     `json:"owner"`
	Risk        string     `json:"risk"`
	Status      string     `json:"status"`
	WindowStart *time.Time `json:"window_start,omitempty"`
	WindowEnd   *time.Time `json:"window_end,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type IncidentRecord struct {
	ID              uint       `json:"id"`
	RecordType      string     `json:"record_type"`
	Title           string     `json:"title"`
	Description     string     `json:"description"`
	AffectedService string     `json:"affected_service"`
	Impact          string     `json:"impact"`
	Owner           string     `json:"owner"`
	RelatedTickets  string     `json:"related_tickets"`
	RootCause       string     `json:"root_cause"`
	Workaround      string     `json:"workaround"`
	Status          string     `json:"status"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	ResolvedAt      *time.Time `json:"resolved_at,omitempty"`
}

type PlatformRepository interface {
	Migrate() error
	ListServices(context.Context, bool) ([]ServiceCatalogItem, error)
	SaveService(context.Context, ServiceCatalogItem) (ServiceCatalogItem, error)
	ListArticles(context.Context, string, bool) ([]KnowledgeArticle, error)
	SaveArticle(context.Context, KnowledgeArticle) (KnowledgeArticle, error)
	ListAssets(context.Context, string) ([]Asset, error)
	SaveAsset(context.Context, Asset) (Asset, error)
	InventorySummary(context.Context, string) (InventorySummary, error)
	InventoryOverview(context.Context, string, string, string) (InventoryOverview, error)
	InventoryMovementHistory(context.Context, InventoryMovementFilter) (InventoryMovementPage, error)
	CreateInventoryItem(context.Context, InventoryItem, string) (InventoryItem, error)
	UpdateInventoryItem(context.Context, InventoryItem, string) (InventoryItem, error)
	ArchiveInventoryItem(context.Context, uint, string) (InventoryItem, error)
	AddInventoryStock(context.Context, uint, int, string, string) (InventoryItem, error)
	IssueInventory(context.Context, InventoryIssue, string) (InventoryIssue, error)
	RegisterAndIssueLaptop(context.Context, InventoryItem, InventoryIssue, string) (InventoryIssue, error)
	TransferInventory(context.Context, uint, InventoryIssue, string) (InventoryIssue, error)
	ReturnInventory(context.Context, uint, int, string, string) (InventoryIssue, error)
	ListChanges(context.Context, string) ([]ChangeRequest, error)
	SaveChange(context.Context, ChangeRequest) (ChangeRequest, error)
	SetChangeStatus(context.Context, uint, string) (ChangeRequest, error)
	ListIncidents(context.Context, string, string) ([]IncidentRecord, error)
	SaveIncident(context.Context, IncidentRecord) (IncidentRecord, error)
	SetIncidentStatus(context.Context, uint, string) (IncidentRecord, error)
	ClaimInboundEmail(context.Context, string) (bool, error)
	InboundEmailStatus(context.Context, string) (string, bool, error)
	CompleteInboundEmail(context.Context, string, string) error
	ReleaseInboundEmail(context.Context, string) error
}

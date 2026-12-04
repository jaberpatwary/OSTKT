package postgres

import (
	"context"
	"errors"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"ticket-system/internal/domain"
)

func newTestInventoryRepositories(t *testing.T) (*gorm.DB, *PlatformRepository, *NotificationRepository) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "inventory.db")), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := NewTicketRepository(db).Migrate(); err != nil {
		t.Fatal(err)
	}
	platform := NewPlatformRepository(db)
	if err := platform.Migrate(); err != nil {
		t.Fatal(err)
	}
	notifications := NewNotificationRepository(db)
	if err := notifications.Migrate(); err != nil {
		t.Fatal(err)
	}
	if err := NewSecurityRepository(db).Migrate(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	return db, platform, notifications
}

func TestInventoryIssueAndReturnsCreateLinkedTickets(t *testing.T) {
	ctx := context.Background()
	db, platform, _ := newTestInventoryRepositories(t)
	item, err := platform.CreateInventoryItem(ctx, domain.InventoryItem{
		Name: "Wireless keyboard", Category: "keyboard", Condition: "good", TotalQuantity: 5,
	}, "Jaber")
	if err != nil {
		t.Fatalf("CreateInventoryItem() error = %v", err)
	}

	issue, err := platform.IssueInventory(ctx, domain.InventoryIssue{
		ItemID: item.ID, EmployeeName: "Sumaiya Islam", EmployeeID: "1383", Department: "Reporting",
		Quantity: 2, AssignmentType: "permanent",
	}, "Jaber")
	if err != nil {
		t.Fatalf("IssueInventory() error = %v", err)
	}
	assertAutoTicket(t, db, issue.AutoTicketNumber, "Equipment handover completed.", "Jaber")
	assertAvailableInventory(t, db, item.ID, 3)

	partial, err := platform.ReturnInventory(ctx, issue.ID, 1, "Rupok", "One unit returned")
	if err != nil || partial.Status != "partially_returned" || partial.ReturnedQuantity != 1 {
		t.Fatalf("partial ReturnInventory() = %#v, %v", partial, err)
	}
	assertAutoTicket(t, db, partial.AutoTicketNumber, "Equipment return received.", "Rupok")
	assertAvailableInventory(t, db, item.ID, 4)

	var ticketCount int64
	if err := db.Model(&ticketRecord{}).Count(&ticketCount).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := platform.ReturnInventory(ctx, issue.ID, 2, "Rupok", "Over-return attempt"); !errors.Is(err, domain.ErrInventoryReturnTooLarge) {
		t.Fatalf("over-return error = %v", err)
	}
	var afterRejectedReturn int64
	if err := db.Model(&ticketRecord{}).Count(&afterRejectedReturn).Error; err != nil || afterRejectedReturn != ticketCount {
		t.Fatalf("rejected return created a ticket: before=%d after=%d error=%v", ticketCount, afterRejectedReturn, err)
	}

	returned, err := platform.ReturnInventory(ctx, issue.ID, 1, "Rupok", "Final unit returned")
	if err != nil || returned.Status != "returned" || returned.ReturnedQuantity != 2 {
		t.Fatalf("final ReturnInventory() = %#v, %v", returned, err)
	}
	assertAutoTicket(t, db, returned.AutoTicketNumber, "Equipment return received.", "Rupok")
	assertAvailableInventory(t, db, item.ID, 5)
	if _, err := platform.ReturnInventory(ctx, issue.ID, 1, "Rupok", "Duplicate return"); !errors.Is(err, domain.ErrInventoryIssueClosed) {
		t.Fatalf("return after close error = %v", err)
	}
	if err := db.Model(&ticketRecord{}).Count(&ticketCount).Error; err != nil || ticketCount != 3 {
		t.Fatalf("final linked ticket count = %d, %v; want 3", ticketCount, err)
	}
}

func TestLaptopReceiptIsRestrictedAndIdempotent(t *testing.T) {
	ctx := context.Background()
	db, platform, notifications := newTestInventoryRepositories(t)
	teamMember := userRecord{Username: "rupok", DisplayName: "Rupok Kumar Roy", Role: "agent", PasswordHash: "test-hash", Active: true}
	recipient := userRecord{Username: "sumaiya", DisplayName: "Sumaiya Islam", Role: "employee", PasswordHash: "test-hash", Active: true}
	outsider := userRecord{Username: "tanvir", DisplayName: "Tanvir Ahmed", Role: "employee", PasswordHash: "test-hash", Active: true}
	for _, user := range []*userRecord{&teamMember, &recipient, &outsider} {
		if err := db.Create(user).Error; err != nil {
			t.Fatal(err)
		}
	}

	issue, err := platform.RegisterAndIssueLaptop(ctx, domain.InventoryItem{
		Name: "ThinkPad", Model: "T14", AssetTag: "LAP-Q-TEST001", SerialNumber: "SERIAL-TEST001",
	}, domain.InventoryIssue{
		EmployeeName: "Sumaiya Islam", EmployeeID: "1383", Department: "Reporting", EmployeePhone: "01700000000",
		AssignmentType: "temporary", DueDate: time.Now().AddDate(0, 0, 7).Format("2006-01-02"), Notes: "QA loan",
	}, "Jaber")
	if err != nil {
		t.Fatalf("RegisterAndIssueLaptop() error = %v", err)
	}
	assertAutoTicket(t, db, issue.AutoTicketNumber, "Equipment handover completed.", "Jaber")

	if err := notifications.CreateForUsers(ctx, []uint{recipient.ID}, domain.NotificationInput{
		EventKey: "inventory:" + formatUint(issue.ID) + ":laptop_receipt:assigned",
		Kind:     "inventory_laptop_receipt", Severity: "info", Title: "Confirm laptop receipt",
		Message: "Confirm receipt of the assigned laptop", Link: "/inventory/laptops",
	}); err != nil {
		t.Fatal(err)
	}

	confirmed, err := notifications.ConfirmLaptopIssueReceipt(ctx, outsider.ID, issue.ID, teamMember.DisplayName, "Not authorized")
	if err != nil || confirmed {
		t.Fatalf("employee confirmation = %v, %v; want false", confirmed, err)
	}
	var ticketCount int64
	if err := db.Model(&ticketRecord{}).Count(&ticketCount).Error; err != nil || ticketCount != 1 {
		t.Fatalf("unauthorized confirmation changed ticket count: %d, %v", ticketCount, err)
	}

	confirmed, err = notifications.ConfirmLaptopIssueReceipt(ctx, recipient.ID, issue.ID, teamMember.DisplayName, "Laptop received in good condition")
	if err != nil || !confirmed {
		t.Fatalf("authorized confirmation = %v, %v", confirmed, err)
	}
	var saved inventoryIssueRecord
	if err := db.First(&saved, issue.ID).Error; err != nil {
		t.Fatal(err)
	}
	if saved.RecipientReceivedAt == nil || saved.RecipientReceivedBy != recipient.DisplayName || saved.RecipientReceivedName != teamMember.DisplayName || saved.RecipientNote != "Laptop received in good condition" {
		t.Fatalf("receipt details were not saved: %#v", saved)
	}
	assertAutoTicket(t, db, saved.AutoTicketNumber, "Equipment receipt confirmed.", recipient.DisplayName)

	confirmed, err = notifications.ConfirmLaptopIssueReceipt(ctx, teamMember.ID, issue.ID, teamMember.DisplayName, "Duplicate confirmation")
	if err != nil || !confirmed {
		t.Fatalf("repeat confirmation = %v, %v", confirmed, err)
	}
	if err := db.Model(&ticketRecord{}).Count(&ticketCount).Error; err != nil || ticketCount != 2 {
		t.Fatalf("repeat confirmation created an extra ticket: count=%d error=%v", ticketCount, err)
	}
	var receiptMovements int64
	if err := db.Model(&inventoryMovementRecord{}).Where("issue_id = ? AND movement_type = ?", issue.ID, "receipt_confirmed").Count(&receiptMovements).Error; err != nil || receiptMovements != 1 {
		t.Fatalf("receipt movement count = %d, %v; want 1", receiptMovements, err)
	}
	var receiptNotification notificationRecord
	if err := db.Where("user_id = ? AND kind = ?", recipient.ID, "inventory_laptop_receipt").First(&receiptNotification).Error; err != nil {
		t.Fatal(err)
	}
	if receiptNotification.ReadAt == nil {
		t.Fatal("confirmed receipt notification was not marked read")
	}
}

func assertAutoTicket(t *testing.T, db *gorm.DB, number, problem, actor string) {
	t.Helper()
	if number == "" {
		t.Fatal("inventory action did not return an auto ticket number")
	}
	var ticket ticketRecord
	if err := db.Where("ticket_number = ?", number).First(&ticket).Error; err != nil {
		t.Fatalf("load auto ticket %q: %v", number, err)
	}
	if ticket.Problem != problem || ticket.CreatedBy != actor || ticket.Status != domain.StatusDone {
		t.Fatalf("auto ticket = %#v; want problem=%q actor=%q status=%q", ticket, problem, actor, domain.StatusDone)
	}
}

func assertAvailableInventory(t *testing.T, db *gorm.DB, itemID uint, want int) {
	t.Helper()
	var item inventoryItemRecord
	if err := db.First(&item, itemID).Error; err != nil {
		t.Fatal(err)
	}
	if item.AvailableQuantity != want {
		t.Fatalf("available quantity = %d, want %d", item.AvailableQuantity, want)
	}
}

func formatUint(value uint) string {
	return strconv.FormatUint(uint64(value), 10)
}

package excel

import (
	"errors"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/xuri/excelize/v2"

	"ticket-system/internal/domain"
)

type Employee = domain.Employee
type EmployeeStore struct {
	mu              sync.RWMutex
	path            string
	sheet           string
	includeInactive bool
	modTime         time.Time
	list            []Employee
	inactiveSkipped int
	lastLoadedAt    time.Time
	lastLoadFailed  bool
}

func NewEmployeeStore(path, sheet string, includeInactive bool) (*EmployeeStore, error) {
	s := &EmployeeStore{path: path, sheet: sheet, includeInactive: includeInactive}
	if err := s.reload(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *EmployeeStore) reload() error {
	info, err := os.Stat(s.path)
	if err != nil {
		s.mu.Lock()
		s.lastLoadFailed = true
		s.mu.Unlock()
		return err
	}
	list, skipped, err := readEmployees(s.path, s.sheet, s.includeInactive)
	if err != nil {
		s.mu.Lock()
		s.lastLoadFailed = true
		s.mu.Unlock()
		return err
	}
	s.mu.Lock()
	s.list = list
	s.modTime = info.ModTime()
	s.inactiveSkipped = skipped
	s.lastLoadedAt = time.Now().UTC()
	s.lastLoadFailed = false
	s.mu.Unlock()
	if skipped > 0 {
		log.Printf("📊 Loaded %d employees from %s → '%s'; skipped %d inactive employees", len(list), s.path, s.sheet, skipped)
	} else {
		log.Printf("📊 Loaded %d employees from %s → '%s'", len(list), s.path, s.sheet)
	}
	return nil
}

// snapshot returns the current list, reloading it first when the workbook changes.
func (s *EmployeeStore) snapshot() []Employee {
	if info, err := os.Stat(s.path); err == nil {
		s.mu.RLock()
		changed := !info.ModTime().Equal(s.modTime)
		s.mu.RUnlock()
		if changed {
			if err := s.reload(); err != nil {
				log.Printf("⚠️ Could not reload the Excel workbook; continuing with the previous list: %v", err)
			}
		}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.list // Reload replaces the full slice, so this read is safe.
}

// Search performs a partial, case-insensitive lookup by name or employee ID.
// Names that start with the query are ranked first.
func (s *EmployeeStore) Search(query string, limit int) []Employee {
	q := normalizeEmployeeSearchQuery(query)
	result := []Employee{}
	if q == "" {
		return result
	}
	phoneQuery := digitsOnly(query)
	var startsWith, contains, identifierMatch []Employee
	for _, e := range s.snapshot() {
		name := normalize(e.Name)
		switch {
		case strings.HasPrefix(name, q):
			startsWith = append(startsWith, e)
		case strings.Contains(name, q):
			contains = append(contains, e)
		case strings.Contains(strings.ToLower(e.EmployeeID), q), strings.Contains(strings.ToLower(e.Email), q):
			identifierMatch = append(identifierMatch, e)
		case phoneQuery != "" && strings.Contains(digitsOnly(e.Phone), phoneQuery):
			identifierMatch = append(identifierMatch, e)
		}
	}
	result = append(result, startsWith...)
	result = append(result, contains...)
	result = append(result, identifierMatch...)
	if len(result) > limit {
		result = result[:limit]
	}
	return result
}

// normalizeEmployeeSearchQuery folds common phonetic spellings of Fokhrul
// into the directory spelling so queries like "fukrul" and "fukrun Hasan"
// find the same employee record.
func normalizeEmployeeSearchQuery(query string) string {
	parts := strings.Fields(normalize(query))
	for i, part := range parts {
		switch part {
		case "fukrul", "fukrun", "fakhrul":
			parts[i] = "fokhrul"
		}
	}
	return strings.Join(parts, " ")
}

func (s *EmployeeStore) All() []Employee {
	return append([]Employee(nil), s.snapshot()...)
}

func (s *EmployeeStore) Status() domain.EmployeeDirectoryStatus {
	if _, err := os.Stat(s.path); err != nil {
		s.mu.Lock()
		s.lastLoadFailed = true
		s.mu.Unlock()
	}
	list := s.snapshot()
	s.mu.RLock()
	defer s.mu.RUnlock()
	status := "ready"
	if s.lastLoadFailed {
		status = "stale"
	}
	return domain.EmployeeDirectoryStatus{Status: status, Records: len(list), InactiveSkipped: s.inactiveSkipped, LastLoadedAt: s.lastLoadedAt, SourceModified: s.modTime}
}

func digitsOnly(value string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, value)
}

// Resolve finds the intended employee before creating a ticket.
// When employeeID is provided, it is matched exactly, which disambiguates duplicate names.
// Otherwise, an exact name match is preferred before trying a partial match.
func (s *EmployeeStore) Resolve(name, employeeID string) []Employee {
	list := s.snapshot()

	if id := strings.TrimSpace(employeeID); id != "" {
		for _, e := range list {
			if strings.EqualFold(e.EmployeeID, id) {
				return []Employee{e}
			}
		}
		return nil
	}

	q := normalize(name)
	if q == "" {
		return nil
	}
	var exact, partial []Employee
	for _, e := range list {
		n := normalize(e.Name)
		if n == q {
			exact = append(exact, e)
		} else if strings.Contains(n, q) {
			partial = append(partial, e)
		}
	}
	if len(exact) > 0 {
		return exact
	}
	return partial
}

// Column headers can appear in any order; columns are identified by their names.
var headerAliases = map[string][]string{
	"name":   {"name", "employee name", "name (as per nid)"},
	"id":     {"hr id", "employeeid", "employee id", "emp id"},
	"dept":   {"department", "dept"},
	"email":  {"ds mail", "email", "office email", "official email"},
	"email2": {"personal email"},
	"phone":  {"contact no.", "contact no", "phone", "mobile"},
	"status": {"status", "active/inactive", "active/ inactive"},
}

func normalizeHeader(h string) string { return strings.ToLower(cleanSpace(h)) }

// findHeaderRow uses the first of the top 15 rows containing both Name and HR ID.
// The Master File worksheet may have title rows such as "The Daily Star" or "Employee List" above it.
func findHeaderRow(rows [][]string) (int, map[string]int, error) {
	for i := 0; i < len(rows) && i < 15; i++ {
		byHeader := map[string]int{}
		for c, h := range rows[i] {
			if key := normalizeHeader(h); key != "" {
				if _, dup := byHeader[key]; !dup {
					byHeader[key] = c
				}
			}
		}
		cols := map[string]int{}
		for field, aliases := range headerAliases {
			for _, a := range aliases {
				if c, ok := byHeader[a]; ok {
					cols[field] = c
					break
				}
			}
		}
		_, hasName := cols["name"]
		_, hasID := cols["id"]
		if hasName && hasID {
			return i, cols, nil
		}
	}
	return 0, nil, errors.New("header row not found; the sheet must contain 'Name' and 'HR ID' columns")
}

// findSheet locates a worksheet by name, ignoring case and surrounding whitespace.
func findSheet(f *excelize.File, want string) (string, error) {
	sheets := f.GetSheetList()
	for _, name := range sheets {
		if strings.EqualFold(strings.TrimSpace(name), strings.TrimSpace(want)) {
			return name, nil
		}
	}
	return "", fmt.Errorf("worksheet '%s' not found; available worksheets: %s", want, strings.Join(sheets, ", "))
}

// readEmployees reads only the requested worksheet ("Master File" by default) and ignores others.
// It returns the employee list and the number of inactive employees skipped.
func readEmployees(path, sheet string, includeInactive bool) ([]Employee, int, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return nil, 0, fmt.Errorf("could not open Excel workbook: %w", err)
	}
	defer f.Close()

	sheetName, err := findSheet(f, sheet)
	if err != nil {
		return nil, 0, err
	}
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, 0, fmt.Errorf("could not read worksheet: %w", err)
	}
	headerIdx, cols, err := findHeaderRow(rows)
	if err != nil {
		return nil, 0, fmt.Errorf("worksheet '%s': %w", sheetName, err)
	}

	list := make([]Employee, 0, len(rows))
	skipped := 0
	for _, row := range rows[headerIdx+1:] {
		get := func(field string) string {
			c, ok := cols[field]
			if !ok || c >= len(row) {
				return ""
			}
			return row[c]
		}
		name := cleanSpace(get("name"))
		if name == "" {
			continue // Skip empty rows.
		}
		if !includeInactive && isInactive(get("status")) {
			skipped++
			continue
		}
		list = append(list, Employee{
			Name:       name,
			EmployeeID: cleanSpace(get("id")),
			Department: cleanSpace(get("dept")),
			Email:      firstEmail(get("email")), // Use only official DS Mail; never fall back to Personal Email.
			Phone:      normalizePhone(get("phone")),
		})
	}
	return list, skipped, nil
}

// "In-Active", "Inactive", "In-Active - Keeron" → true
func isInactive(status string) bool {
	s := strings.NewReplacer("-", "", " ", "", "_", "").Replace(strings.ToLower(status))
	return strings.HasPrefix(s, "inactive")
}

// Excel cells can contain invisible characters (LRM, zero-width space, or BOM); remove them.
var invisibleChars = strings.NewReplacer("\u200e", "", "\u200f", "", "\u200b", "", "\ufeff", "", "\u00a0", " ")

func cleanSpace(s string) string {
	return strings.Join(strings.Fields(invisibleChars.Replace(s)), " ")
}
func normalize(s string) string { return strings.ToLower(cleanSpace(s)) }

var emailRe = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)

// firstEmail returns the first valid email, ignoring placeholders such as "-", "0", or a trailing semicolon.
func firstEmail(values ...string) string {
	for _, v := range values {
		if m := emailRe.FindString(v); m != "" {
			return strings.ToLower(m)
		}
	}
	return ""
}

var (
	phoneSeparators = regexp.MustCompile(`[\n,;/]+`)
	bdMobile        = regexp.MustCompile(`^01[3-9]\d{8}$`)
)

// normalizePhone selects the first valid mobile number, removes dashes and spaces,
// restores a leading 0 lost when Excel treats the value as a number, and converts +880 to 0.
func normalizePhone(raw string) string {
	fallback := ""
	for _, part := range phoneSeparators.Split(raw, -1) {
		digits := strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}
			return -1
		}, part)
		switch {
		case len(digits) == 13 && strings.HasPrefix(digits, "880"):
			digits = "0" + digits[3:]
		case len(digits) == 10 && digits[0] == '1':
			digits = "0" + digits
		}
		if bdMobile.MatchString(digits) {
			return digits
		}
		if fallback == "" && len(digits) >= 6 { // Landlines and other numbers.
			fallback = digits
		}
	}
	return fallback
}

// writeSampleExcel creates an employees.xlsx workbook with sample data (go run . -sample-excel).
func writeSampleExcel(path string) error {
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("%s already exists; remove it before running this command again", path)
	}
	f := excelize.NewFile()
	defer f.Close()

	// Match the real workbook's worksheet name and column headers.
	const sheet = "Master File"
	if err := f.SetSheetName("Sheet1", sheet); err != nil {
		return err
	}
	rows := [][]string{
		{"Status", "HR ID", "Name", "Designation", "Department", "Contact No.", "DS Mail", "Personal Email"},
		{"Active", "1001", "Rahim Uddin", "Executive", "IT", "01711111111", "rahim@company.com", ""},
		{"Active", "1002", "Karim Ahmed", "Senior Executive", "HR & Admin", "01822222222", "karim@company.com", ""},
		{"Active", "1003", "Fatema Begum", "Accountant", "Finance", "01544444444", "fatema@company.com", ""},
		{"Active", "1010", "Hasan Ali", "Officer", "Finance", "01366666666", "hasan.ali@company.com", ""},
		{"Active", "1011", "Hasan Ali", "Officer", "Sales", "01477777777", "-", "hasan.ali@gmail.com"},
		{"Active", "1020", "Sakib Hasan", "Reporter", "Reporting", "01788888888", "sakib@company.com", ""},
		{"In-Active", "1030", "Rahim Mia", "Officer", "HR & Admin", "01933333333", "rahim.mia@company.com", ""},
	}

	textStyle, err := f.NewStyle(&excelize.Style{NumFmt: 49}) // 49 = "@" (Text), preserving the phone's leading 0.
	if err != nil {
		return err
	}
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font:   &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill:   excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"2563EB"}},
		NumFmt: 49,
	})
	if err != nil {
		return err
	}
	if err := f.SetColStyle(sheet, "A:H", textStyle); err != nil {
		return err
	}
	if err := f.SetColWidth(sheet, "A", "H", 22); err != nil {
		return err
	}
	for r, row := range rows {
		for c, val := range row {
			cell, err := excelize.CoordinatesToCellName(c+1, r+1)
			if err != nil {
				return err
			}
			if err := f.SetCellStr(sheet, cell, val); err != nil {
				return err
			}
		}
	}
	if err := f.SetCellStyle(sheet, "A1", "H1", headerStyle); err != nil {
		return err
	}
	return f.SaveAs(path)
}

func WriteSampleWorkbook(path string) error {
	return writeSampleExcel(path)
}

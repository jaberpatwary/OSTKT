package mailbox

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"html"
	"io"
	"log"
	"mime"
	"net"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/emersion/go-imap"
	imapclient "github.com/emersion/go-imap/client"
	"github.com/emersion/go-message"
	messageMail "github.com/emersion/go-message/mail"
	xhtml "golang.org/x/net/html"

	"ticket-system/internal/config"
	"ticket-system/internal/domain"
	"ticket-system/internal/usecase"
)

const (
	maxMessagesPerPoll = 100
	maxMessageBytes    = 2 << 20
	maxTaskTextRunes   = 2000
)

type taskCreator interface {
	CreateFromEmail(context.Context, usecase.CreateTaskInput, string) (domain.Task, bool, error)
}

type userDirectory interface {
	ListUsers(context.Context) ([]domain.User, error)
}

type activityRecorder interface {
	Record(context.Context, domain.User, string, uint, string, string) (domain.WorkActivity, error)
}

type taskNotifier interface {
	NotifyTaskEvent(context.Context, domain.Task, string, string) error
}

// Inbox polls a dedicated IMAP mailbox and converts unseen messages to tasks.
type Inbox struct {
	cfg        config.Config
	tasks      taskCreator
	users      userDirectory
	activities activityRecorder
	notifier   taskNotifier
	logger     *log.Logger
}

func New(cfg config.Config, tasks taskCreator, users userDirectory, activities activityRecorder, notifier taskNotifier, logger *log.Logger) *Inbox {
	if logger == nil {
		logger = log.Default()
	}
	return &Inbox{cfg: cfg, tasks: tasks, users: users, activities: activities, notifier: notifier, logger: logger}
}

func (w *Inbox) Enabled() bool {
	return strings.TrimSpace(w.cfg.MailIMAPHost) != "" &&
		strings.TrimSpace(w.cfg.MailIMAPUsername) != "" &&
		w.cfg.MailIMAPPassword != "" && w.tasks != nil
}

func (w *Inbox) Run(ctx context.Context) {
	if !w.Enabled() {
		return
	}
	w.logger.Printf("mail-to-task enabled for %s/%s; poll interval %s", w.cfg.MailIMAPHost, w.cfg.MailIMAPFolder, w.cfg.MailPollInterval)
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		if err := w.poll(ctx); err != nil && ctx.Err() == nil {
			w.logger.Printf("mail-to-task poll failed: %v", err)
		}
		timer.Reset(w.cfg.MailPollInterval)
	}
}

func (w *Inbox) poll(ctx context.Context) error {
	address := net.JoinHostPort(w.cfg.MailIMAPHost, fmt.Sprintf("%d", w.cfg.MailIMAPPort))
	dialer := &net.Dialer{Timeout: 15 * time.Second}
	client, err := imapclient.DialWithDialerTLS(dialer, address, &tls.Config{
		ServerName: w.cfg.MailIMAPHost,
		MinVersion: tls.VersionTLS12,
	})
	if err != nil {
		return fmt.Errorf("connect to IMAP server: %w", err)
	}
	client.Timeout = 30 * time.Second
	defer func() { _ = client.Logout() }()
	if err := client.Login(w.cfg.MailIMAPUsername, w.cfg.MailIMAPPassword); err != nil {
		return fmt.Errorf("authenticate to IMAP server: %w", err)
	}
	folder := strings.TrimSpace(w.cfg.MailIMAPFolder)
	if folder == "" {
		folder = "INBOX"
	}
	if _, err := client.Select(folder, false); err != nil {
		return fmt.Errorf("select IMAP folder %q: %w", folder, err)
	}
	criteria := imap.NewSearchCriteria()
	criteria.WithoutFlags = []string{imap.SeenFlag}
	uids, err := client.UidSearch(criteria)
	if err != nil {
		return fmt.Errorf("search for new mail: %w", err)
	}
	sort.Slice(uids, func(i, j int) bool { return uids[i] < uids[j] })
	if len(uids) > maxMessagesPerPoll {
		uids = uids[:maxMessagesPerPoll]
	}
	users := []domain.User(nil)
	if w.users != nil && len(uids) > 0 {
		loadedUsers, userErr := w.users.ListUsers(ctx)
		if userErr != nil {
			w.logger.Printf("mail-to-task user lookup failed: %v", userErr)
		} else {
			users = loadedUsers
		}
	}
	for _, uid := range uids {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := w.processUID(ctx, client, uid, users); err != nil {
			w.logger.Printf("mail-to-task message UID %d failed: %v", uid, err)
		}
	}
	return nil
}

func (w *Inbox) processUID(ctx context.Context, client *imapclient.Client, uid uint32, users []domain.User) error {
	meta, err := fetchMessage(client, uid, []imap.FetchItem{imap.FetchUid, imap.FetchEnvelope, imap.FetchRFC822Size}, nil)
	if err != nil {
		return err
	}
	if meta == nil {
		return nil
	}
	messageID := ""
	subject := ""
	fromName := ""
	fromAddress := ""
	ccAddresses := []string(nil)
	if meta.Envelope != nil {
		messageID = meta.Envelope.MessageId
		subject, _ = new(mime.WordDecoder).DecodeHeader(meta.Envelope.Subject)
		fromName, fromAddress = envelopeSender(meta.Envelope)
		ccAddresses = envelopeAddresses(meta.Envelope.Cc)
	}
	body := ""
	oversized := meta.Size > maxMessageBytes
	if !oversized {
		section := &imap.BodySectionName{Peek: true}
		full, fetchErr := fetchMessage(client, uid, []imap.FetchItem{imap.FetchUid, section.FetchItem()}, section)
		if fetchErr != nil {
			return fetchErr
		}
		if full != nil {
			literal := full.GetBody(section)
			if literal != nil {
				raw, readErr := io.ReadAll(io.LimitReader(literal, maxMessageBytes+1))
				if readErr != nil {
					return fmt.Errorf("read email body: %w", readErr)
				}
				if len(raw) > maxMessageBytes {
					oversized = true
				} else {
					parsed, parseErr := parseMessage(raw)
					if parseErr != nil {
						return parseErr
					}
					if parsed.MessageID != "" {
						messageID = parsed.MessageID
					}
					if parsed.Subject != "" {
						subject = parsed.Subject
					}
					if parsed.FromName != "" {
						fromName = parsed.FromName
					}
					if parsed.FromAddress != "" {
						fromAddress = parsed.FromAddress
					}
					if len(parsed.CcAddresses) > 0 {
						ccAddresses = parsed.CcAddresses
					}
					body = parsed.Text
				}
			}
		}
	}
	stableID := stableMessageID(messageID, w.cfg.MailIMAPUsername, uid)
	createdBy := emailCreator(fromAddress, fromName, users)
	if subject == "" {
		subject = "Email task from " + createdBy
	}
	title := truncateRunes(strings.TrimSpace(subject), 160)
	body = stripEmailSignature(body, createdBy, fromName, fromAddress)
	assignedTo := usecase.DefaultTaskAssignee
	if ccAssignee, ok := resolveCCAssignee(users, ccAddresses); ok {
		assignedTo = ccAssignee
	} else if len(ccAddresses) > 0 {
		assignedTo = usecase.DefaultTaskAssignee
		w.logger.Printf("mail-to-task CC addresses did not match an active user")
	}
	description := buildTaskDescription(body, oversized)
	task, created, err := w.tasks.CreateFromEmail(ctx, usecase.CreateTaskInput{
		Title: title, Description: description, CreatedBy: createdBy,
		AssignedTo: assignedTo, Priority: "medium",
	}, stableID)
	if err != nil {
		return fmt.Errorf("create task from email: %w", err)
	}
	if created {
		actor := domain.User{DisplayName: createdBy, Role: "email"}
		if w.activities != nil {
			if _, err := w.activities.Record(ctx, actor, "task", task.ID, "created", "Task created from incoming email: "+task.Title); err != nil {
				w.logger.Printf("mail-to-task activity record failed for TSK-%06d: %v", task.ID, err)
			}
		}
		if w.notifier != nil {
			if err := w.notifier.NotifyTaskEvent(ctx, task, "created", task.Title+" · Given by: "+task.CreatedBy+" · Assigned to: "+task.AssignedTo); err != nil {
				w.logger.Printf("mail-to-task notification failed for TSK-%06d: %v", task.ID, err)
			}
		}
		w.logger.Printf("created task TSK-%06d from incoming email", task.ID)
	}
	set := new(imap.SeqSet)
	set.AddNum(uid)
	if err := client.UidStore(set, imap.FormatFlagsOp(imap.AddFlags, true), []interface{}{imap.SeenFlag}, nil); err != nil {
		return fmt.Errorf("mark email as processed: %w", err)
	}
	return nil
}

func fetchMessage(client *imapclient.Client, uid uint32, items []imap.FetchItem, bodySection *imap.BodySectionName) (*imap.Message, error) {
	set := new(imap.SeqSet)
	set.AddNum(uid)
	messages := make(chan *imap.Message, 1)
	if err := client.UidFetch(set, items, messages); err != nil {
		return nil, fmt.Errorf("fetch email UID %d: %w", uid, err)
	}
	for message := range messages {
		if bodySection == nil || message.GetBody(bodySection) != nil || message.Envelope != nil {
			return message, nil
		}
	}
	return nil, nil
}

type parsedMessage struct {
	MessageID   string
	Subject     string
	FromName    string
	FromAddress string
	CcAddresses []string
	Text        string
}

func parseMessage(raw []byte) (parsedMessage, error) {
	reader, err := messageMail.CreateReader(bytes.NewReader(raw))
	if err != nil && !message.IsUnknownCharset(err) {
		return parsedMessage{}, fmt.Errorf("parse email MIME: %w", err)
	}
	if reader == nil {
		return parsedMessage{}, fmt.Errorf("parse email MIME: no message reader")
	}
	defer reader.Close()
	result := parsedMessage{MessageID: strings.TrimSpace(strings.Trim(reader.Header.Get("Message-ID"), "<>"))}
	result.Subject, _ = reader.Header.Subject()
	if addresses, addressErr := reader.Header.AddressList("From"); addressErr == nil && len(addresses) > 0 {
		result.FromName = strings.TrimSpace(addresses[0].Name)
		result.FromAddress = strings.TrimSpace(addresses[0].Address)
	}
	if addresses, addressErr := reader.Header.AddressList("Cc"); addressErr == nil {
		for _, address := range addresses {
			if address != nil && strings.TrimSpace(address.Address) != "" {
				result.CcAddresses = append(result.CcAddresses, strings.TrimSpace(address.Address))
			}
		}
	}
	var htmlFallback string
	for {
		part, partErr := reader.NextPart()
		if partErr == io.EOF {
			break
		}
		if partErr != nil && !message.IsUnknownCharset(partErr) {
			return parsedMessage{}, fmt.Errorf("read email MIME part: %w", partErr)
		}
		if part == nil {
			continue
		}
		if _, ok := part.Header.(*messageMail.AttachmentHeader); ok {
			_, _ = io.Copy(io.Discard, part.Body)
			continue
		}
		inline, ok := part.Header.(*messageMail.InlineHeader)
		if !ok {
			_, _ = io.Copy(io.Discard, part.Body)
			continue
		}
		contentTypeHeader := strings.TrimSpace(inline.Get("Content-Type"))
		contentType, _, contentTypeErr := mime.ParseMediaType(contentTypeHeader)
		if contentTypeErr != nil || contentType == "" {
			if contentTypeHeader == "" {
				contentType = "text/plain"
			} else {
				_, _ = io.Copy(io.Discard, part.Body)
				continue
			}
		}
		if contentType != "text/plain" && contentType != "text/html" {
			_, _ = io.Copy(io.Discard, part.Body)
			continue
		}
		text, readErr := io.ReadAll(io.LimitReader(part.Body, 128<<10))
		if readErr != nil {
			return parsedMessage{}, fmt.Errorf("read email text: %w", readErr)
		}
		value := strings.TrimSpace(string(text))
		if contentType == "text/plain" && result.Text == "" {
			result.Text = stripHTMLComments(value)
		} else if contentType == "text/html" && htmlFallback == "" {
			htmlFallback = htmlToText(value)
		}
	}
	if result.Text == "" {
		result.Text = htmlFallback
	}
	result.Subject = strings.TrimSpace(result.Subject)
	return result, nil
}

func stripHTMLComments(value string) string {
	for {
		start := strings.Index(value, "<!--")
		if start < 0 {
			return strings.TrimSpace(value)
		}
		endOffset := strings.Index(value[start+4:], "-->")
		if endOffset < 0 {
			return strings.TrimSpace(value[:start])
		}
		end := start + 4 + endOffset + 3
		prefixEnd := start
		if prefixEnd > 0 && value[prefixEnd-1] == '\\' {
			prefixEnd--
		}
		value = value[:prefixEnd] + value[end:]
	}
}

// ExtractEmailBody returns the readable message body without common signatures.
func ExtractEmailBody(raw []byte, identityHints ...string) (string, error) {
	parsed, err := parseMessage(raw)
	if err != nil {
		return "", err
	}
	identities := append([]string{parsed.FromName, parsed.FromAddress}, identityHints...)
	return stripEmailSignature(parsed.Text, identities...), nil
}

func envelopeSender(envelope *imap.Envelope) (string, string) {
	for _, address := range envelope.From {
		if address == nil {
			continue
		}
		name, _ := new(mime.WordDecoder).DecodeHeader(address.PersonalName)
		name = strings.TrimSpace(name)
		mailbox := strings.TrimSpace(address.MailboxName)
		host := strings.TrimSpace(address.HostName)
		if mailbox == "" || host == "" {
			continue
		}
		return name, mailbox + "@" + host
	}
	return "", ""
}

func envelopeAddresses(addresses []*imap.Address) []string {
	result := make([]string, 0, len(addresses))
	for _, address := range addresses {
		if address == nil {
			continue
		}
		mailbox := strings.TrimSpace(address.MailboxName)
		host := strings.TrimSpace(address.HostName)
		if mailbox != "" && host != "" {
			result = append(result, mailbox+"@"+host)
		}
	}
	return result
}

func resolveCCAssignee(users []domain.User, addresses []string) (string, bool) {
	for _, address := range addresses {
		if assignedTo := resolveMailboxUser(users, address); assignedTo != "" {
			return assignedTo, true
		}
	}
	return "", false
}

func emailCreator(fromAddress, fromName string, users []domain.User) string {
	if user, ok := mailboxUser(users, fromAddress); ok {
		if name := strings.TrimSpace(user.DisplayName); name != "" {
			return truncateRunes(name, 256)
		}
		return truncateRunes(strings.TrimSpace(user.Username), 256)
	}
	if key := mailboxIdentity(fromAddress); key != "" {
		return truncateRunes(key, 256)
	}
	if name := strings.TrimSpace(fromName); name != "" {
		return truncateRunes(name, 256)
	}
	return "Email sender"
}

func resolveMailboxUser(users []domain.User, identity string) string {
	user, ok := mailboxUser(users, identity)
	if !ok {
		return ""
	}
	if name := strings.TrimSpace(user.DisplayName); name != "" {
		return name
	}
	return strings.TrimSpace(user.Username)
}

func mailboxUser(users []domain.User, identity string) (domain.User, bool) {
	key := mailboxIdentity(identity)
	if key == "" {
		return domain.User{}, false
	}
	for _, user := range users {
		if !user.Active {
			continue
		}
		if key == mailboxIdentity(user.Username) || key == mailboxIdentity(user.Email) {
			return user, true
		}
	}
	displayKey := normalizeIdentity(identity)
	for _, user := range users {
		if user.Active && displayKey != "" && displayKey == normalizeIdentity(user.DisplayName) {
			return user, true
		}
	}
	return domain.User{}, false
}

func mailboxIdentity(value string) string {
	value = strings.TrimSpace(value)
	if at := strings.LastIndex(value, "@"); at >= 0 {
		value = value[:at]
	}
	return normalizeIdentity(value)
}

func normalizeIdentity(value string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(value)), " "))
}

func stableMessageID(messageID, mailbox string, uid uint32) string {
	messageID = strings.TrimSpace(strings.Trim(messageID, "<>"))
	if messageID == "" {
		messageID = fmt.Sprintf("imap:%s:%d", strings.ToLower(strings.TrimSpace(mailbox)), uid)
	}
	if len(messageID) <= 320 {
		return messageID
	}
	digest := sha256.Sum256([]byte(messageID))
	return "sha256:" + hex.EncodeToString(digest[:])
}

func buildTaskDescription(body string, oversized bool) string {
	if oversized {
		return "Email exceeded the 2 MB import limit. Open the original message in the task mailbox for the full body."
	}
	body = stripHTMLComments(body)
	if body == "" {
		return "No readable body text was found in the email."
	}
	return truncateRunes(body, maxTaskTextRunes)
}

func htmlToText(value string) string {
	tokenizer := xhtml.NewTokenizer(strings.NewReader(value))
	var result strings.Builder
	for {
		tokenType := tokenizer.Next()
		if tokenType == xhtml.ErrorToken {
			break
		}
		token := tokenizer.Token()
		if tokenType == xhtml.TextToken {
			text := strings.TrimSpace(html.UnescapeString(token.Data))
			if text != "" {
				if result.Len() > 0 && result.String()[result.Len()-1] != '\n' {
					result.WriteByte(' ')
				}
				result.WriteString(text)
			}
		} else if tokenType == xhtml.StartTagToken || tokenType == xhtml.EndTagToken || tokenType == xhtml.SelfClosingTagToken {
			if isHTMLBlockTag(token.Data) && result.Len() > 0 && result.String()[result.Len()-1] != '\n' {
				result.WriteByte('\n')
			}
		}
	}
	return strings.TrimSpace(strings.ReplaceAll(result.String(), "\r", ""))
}

func isHTMLBlockTag(tag string) bool {
	switch strings.ToLower(tag) {
	case "address", "article", "blockquote", "br", "div", "footer", "h1", "h2", "h3", "li", "p", "section", "table", "tr":
		return true
	default:
		return false
	}
}

func stripEmailSignature(body string, identities ...string) string {
	body = strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\r", "\n")
	lines := strings.Split(body, "\n")
	for index, line := range lines {
		trimmed := strings.TrimSpace(line)
		lower := strings.ToLower(trimmed)
		if trimmed == "--" || strings.HasPrefix(lower, "sent from my ") || strings.HasPrefix(lower, "sent from outlook") || strings.HasPrefix(lower, "get outlook for ") || strings.HasPrefix(lower, "sent via ") {
			return strings.TrimSpace(strings.Join(lines[:index], "\n"))
		}
	}

	start := len(lines) - 12
	if start < 0 {
		start = 0
	}
	for index := start; index < len(lines); index++ {
		if !matchesSenderIdentity(lines[index], identities) {
			continue
		}
		cutoff := index
		for previous := index - 1; previous >= start && index-previous <= 4; previous-- {
			if strings.TrimSpace(lines[previous]) == "" || isEmailSignoff(lines[previous]) {
				cutoff = previous
				continue
			}
			break
		}
		return strings.TrimSpace(strings.Join(lines[:cutoff], "\n"))
	}

	for index := start; index < len(lines); index++ {
		if !isEmailSignoff(lines[index]) {
			continue
		}
		for _, following := range lines[index+1:] {
			if looksLikeSignatureContact(following) {
				return strings.TrimSpace(strings.Join(lines[:index], "\n"))
			}
		}
	}
	return strings.TrimSpace(body)
}

func matchesSenderIdentity(line string, identities []string) bool {
	lineKey := normalizeIdentity(strings.Trim(line, " \t,;|"))
	if lineKey == "" {
		return false
	}
	for _, identity := range identities {
		key := normalizeIdentity(identity)
		if at := strings.LastIndex(key, "@"); at >= 0 {
			key = key[:at]
		}
		if key == "" {
			continue
		}
		if lineKey == key || strings.HasPrefix(lineKey, key+" |") || strings.HasPrefix(lineKey, key+" -") {
			return true
		}
	}
	return false
}

func isEmailSignoff(line string) bool {
	value := strings.ToLower(strings.TrimSpace(strings.TrimRight(line, ",.!;:")))
	switch value {
	case "regards", "best regards", "kind regards", "warm regards", "with regards", "thanks", "thank you", "many thanks", "sincerely", "cheers", "respectfully":
		return true
	default:
		return false
	}
}

func looksLikeSignatureContact(line string) bool {
	value := strings.ToLower(strings.TrimSpace(line))
	if value == "" {
		return false
	}
	if strings.Contains(value, "@") || strings.Contains(value, "www.") || strings.Contains(value, "http://") || strings.Contains(value, "https://") {
		return true
	}
	digits := 0
	for _, char := range value {
		if char >= '0' && char <= '9' {
			digits++
		}
	}
	return digits >= 7
}

func truncateRunes(value string, limit int) string {
	value = strings.TrimSpace(value)
	if limit <= 0 || utf8.RuneCountInString(value) <= limit {
		return value
	}
	runes := []rune(value)
	return string(runes[:limit])
}

package httpapi

import (
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"regexp"
	"sort"
	"strings"
	groqapi "ticket-system/internal/adapter/groq"
	"ticket-system/internal/domain"
	"ticket-system/internal/usecase"
	"time"
	"unicode"
	"unicode/utf8"
)

func (h *Handler) assistantTeamNames(ctx context.Context) []string {
	if h.security == nil {
		return append([]string(nil), assistantAssignees...)
	}
	users, err := h.security.ListUsers(ctx)
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(users))
	seen := make(map[string]struct{}, len(users))
	for _, user := range users {
		if !user.Active || user.Role != "admin" && user.Role != "manager" && user.Role != "agent" {
			continue
		}
		name := strings.TrimSpace(user.DisplayName)
		if name == "" {
			name = strings.TrimSpace(user.Username)
		}
		key := normalizeAssistantPersonName(name)
		if key == "" {
			continue
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		names = append(names, name)
	}
	return names
}

func resolveAssistantAssigneeFrom(value string, candidates []string) string {
	value = strings.TrimSpace(strings.Trim(value, " \t\r\n.,:;()\"'"))
	key := normalizeAssistantPersonName(value)
	if key == "" {
		return ""
	}
	wanted := strings.Fields(key)
	matches := make(map[string]struct{})
	canonicalAlias := assistantAssigneeAliases[key]
	for _, name := range candidates {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		nameKey := normalizeAssistantPersonName(name)
		if nameKey == key || canonicalAlias != "" && nameKey == normalizeAssistantPersonName(canonicalAlias) {
			matches[name] = struct{}{}
			continue
		}
		nameTokens := strings.Fields(nameKey)
		allPartsMatch := true
		for _, part := range wanted {
			partMatches := false
			for _, nameToken := range nameTokens {
				if strings.HasPrefix(nameToken, part) || len([]rune(part)) >= 4 && assistantTokenSimilarity(part, nameToken) >= 0.72 {
					partMatches = true
					break
				}
			}
			if !partMatches {
				allPartsMatch = false
				break
			}
		}
		if allPartsMatch {
			matches[name] = struct{}{}
		}
	}
	if len(matches) != 1 {
		return ""
	}
	for name := range matches {
		return name
	}
	return ""
}

func lastAssistantAssigneeMentionFrom(text string, candidates []string) string {
	spans := regexp.MustCompile(`(?i)[\pL\pN]+`).FindAllStringIndex(text, -1)
	tokens := make([]string, len(spans))
	for index, span := range spans {
		tokens[index] = text[span[0]:span[1]]
	}
	lastName, lastEnd := "", -1
	for start := range tokens {
		for width := 1; width <= 5 && start+width <= len(tokens); width++ {
			name := resolveAssistantAssigneeFrom(strings.Join(tokens[start:start+width], " "), candidates)
			if end := start + width; name != "" && end >= lastEnd {
				lastName, lastEnd = name, end
			}
		}
	}
	return lastName
}

func (h *Handler) assistantStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"enabled": true, "ai_enabled": h.assistant.Enabled()})
}

func (h *Handler) assistantTranscribe(c *gin.Context) {
	if !h.assistant.Enabled() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Groq API is not configured yet"})
		return
	}
	if !h.allowAssistantRequest(c.Request.Context(), "assistant:"+c.ClientIP(), time.Now()) {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many voice requests. Wait a minute and try again."})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 12<<20)
	file, header, err := c.Request.FormFile("audio")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "audio recording is missing or too large"})
		return
	}
	defer file.Close()
	if header.Size == 0 || header.Size > 10<<20 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "audio must be between 1 byte and 10 MB"})
		return
	}
	language := strings.ToLower(strings.TrimSpace(c.PostForm("language")))
	if language == "" {
		language = "auto"
	}
	if language != "auto" && language != "bn" && language != "en" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "language must be auto, bn, or en"})
		return
	}
	transcript, err := h.assistant.Transcribe(c.Request.Context(), header.Filename, file, language)
	if err != nil {
		log.Printf("assistant transcription failed: %v", err)
		if isAssistantRateLimited(err) {
			c.Header("Retry-After", "60")
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Voice assistant is busy right now. Please wait a minute and try again."})
			return
		}
		c.JSON(http.StatusBadGateway, gin.H{"error": "speech transcription failed; check Groq limits and try again"})
		return
	}
	if !containsSpeechWords(transcript) {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": "no speech was detected; please speak louder and try again"})
		return
	}
	if len([]rune(transcript)) > 1200 {
		transcript = string([]rune(transcript)[:1200])
	}
	c.JSON(http.StatusOK, gin.H{"text": transcript})
}

func containsSpeechWords(text string) bool {
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return true
		}
	}
	return false
}

func resolveAssistantAssignee(value string) string {
	key := normalizeAssistantPersonName(value)
	for _, name := range assistantAssignees {
		if normalizeAssistantPersonName(name) == key {
			return name
		}
	}
	return assistantAssigneeAliases[key]
}

// resolveAssistantAssigneeMention accepts a unique first-name mention while
// still resolving it against the configured IT team only.
func resolveAssistantAssigneeMention(value string) string {
	value = strings.TrimSpace(strings.Trim(value, " \t\r\n.,:;()\"'"))
	if name := resolveAssistantAssignee(value); name != "" {
		return name
	}
	key := normalizeAssistantPersonName(value)
	if key == "" {
		return ""
	}
	if alias := assistantAssigneeAliases[key]; alias != "" {
		return alias
	}
	wanted := strings.Fields(key)
	matches := make(map[string]struct{})
	for _, name := range assistantAssignees {
		nameTokens := strings.Fields(normalizeAssistantPersonName(name))
		allPartsMatch := true
		for _, part := range wanted {
			partMatches := false
			for _, nameToken := range nameTokens {
				if strings.HasPrefix(nameToken, part) || (len([]rune(part)) >= 4 && assistantTokenSimilarity(part, nameToken) >= 0.72) {
					partMatches = true
					break
				}
			}
			if !partMatches {
				allPartsMatch = false
				break
			}
		}
		if allPartsMatch {
			matches[name] = struct{}{}
		}
	}
	if len(matches) != 1 {
		return ""
	}
	for name := range matches {
		return name
	}
	return ""
}

func resolveTaskAssigneeMention(value string) string {
	value = strings.TrimSpace(strings.Trim(value, " \t\r\n.,:;()\"'"))
	if strings.EqualFold(value, usecase.DefaultTaskAssignee) {
		return usecase.DefaultTaskAssignee
	}
	return resolveAssistantAssigneeMention(value)
}

func normalizeAssistantValue(value string) string {
	return strings.ToLower(strings.Join(strings.Fields(value), " "))
}

func normalizeAssistantPersonName(value string) string {
	var tokens []string
	for _, token := range assistantNameTokens(value) {
		switch token {
		case "bhai", "vai", "bhaiya", "bhaiyer", "vaiyer", "apu", "apa", "sir", "madam", "mr", "mrs", "miss", "md", "er", "ar", "r", "জনাব", "ভাই", "ভাইয়ের", "ভাইয়ের", "এর", "র", "আপু", "আপা", "স্যার", "ম্যাডাম":
			continue
		}
		tokens = append(tokens, token)
	}
	return strings.Join(tokens, " ")
}

func assistantEmployeeNameMatches(candidate, requested string) bool {
	wanted := strings.Fields(normalizeAssistantPersonName(requested))
	if len(wanted) == 0 {
		return false
	}
	canonical := strings.Fields(normalizeAssistantPersonName(candidate))
	if strings.Join(canonical, " ") == strings.Join(wanted, " ") {
		return true
	}
	canonicalSet := make(map[string]struct{}, len(canonical))
	for _, token := range canonical {
		canonicalSet[token] = struct{}{}
	}
	for _, token := range wanted {
		if _, ok := canonicalSet[token]; !ok {
			return false
		}
	}
	return true
}

func findAssistantEmployeeMatches(requested string, employees []domain.Employee, limit int) []domain.Employee {
	matches := make([]domain.Employee, 0)
	for _, employee := range employees {
		if assistantEmployeeNameMatches(employee.Name, requested) {
			matches = append(matches, employee)
		}
	}
	if limit > 0 && len(matches) > limit {
		matches = matches[:limit]
	}
	return matches
}

func isAssistantRateLimited(err error) bool {
	return err != nil && strings.Contains(err.Error(), "HTTP 429")
}

// fallbackTicketDetails keeps chat usable when Groq is unavailable. It uses the
// employee directory and the IT team list, while preserving the user's issue text.
func fallbackTicketDetails(messages []groqapi.Message, employees []domain.Employee, assignees []string) groqapi.TicketDetails {
	var text strings.Builder
	for _, message := range messages {
		if message.Role == "user" && !strings.HasPrefix(strings.ToLower(message.Content), "employee selected by user:") {
			text.WriteByte(' ')
			text.WriteString(message.Content)
		}
	}
	all := strings.TrimSpace(text.String())
	result := groqapi.TicketDetails{}
	firstEmployeeIndex := len(all) + 1
	for _, employee := range employees {
		name := strings.TrimSpace(employee.Name)
		if name != "" {
			if index := strings.Index(strings.ToLower(all), strings.ToLower(name)); index >= 0 && index < firstEmployeeIndex {
				firstEmployeeIndex = index
				result.EmployeeName = name
			}
		}
	}
	if result.EmployeeName == "" {
		matches := relevantAssistantEmployees(messages, employees, 2)
		if len(matches) == 1 {
			result.EmployeeName = matches[0].Name
		}
	}
	result.Assignee = fallbackAssigneeFromText(all)
	if result.Assignee == "" && result.EmployeeName != "" {
		result.Assignee = fallbackAssigneeAfterEmployee(all, result.EmployeeName)
	}
	problem := all
	if result.EmployeeName != "" {
		problem = strings.ReplaceAll(problem, result.EmployeeName, "")
	}
	problem = regexp.MustCompile(`(?i)\bassign(?:ed)?\s*(?:to|by)?\s*[\pL.]+(?:\s+[\pL.]+){0,5}\s*$`).ReplaceAllString(problem, "")
	problem = strings.TrimSpace(strings.Trim(problem, " ,:;.-"))
	result.Problem = problem
	return result
}

func fallbackAssigneeAfterEmployee(text, employeeName string) string {
	employeeName = strings.TrimSpace(employeeName)
	if employeeName == "" {
		return ""
	}
	employeeIndex := strings.Index(strings.ToLower(text), strings.ToLower(employeeName))
	if employeeIndex < 0 {
		return ""
	}
	text = text[:employeeIndex] + text[employeeIndex+len(employeeName):]
	return lastAssistantAssigneeMention(text)
}

func fallbackAssigneeFromText(text string) string {
	match := regexp.MustCompile(`(?i)\b(?:assign|assing)(?:ed|ee|ing)?\s*(?:to\s*)?(.+)$`).FindStringSubmatch(text)
	if len(match) > 1 {
		clause := regexp.MustCompile(`(?i)\b(?:for|because|priority|due|task details|description)\b.*$`).ReplaceAllString(match[1], "")
		clause = strings.TrimSpace(strings.Trim(clause, " \t\r\n.,:;()\"'"))
		if name := resolveAssistantAssigneeMention(clause); name != "" {
			return name
		}
		words := strings.Fields(clause)
		for size := 1; size <= len(words) && size <= 5; size++ {
			if name := resolveAssistantAssigneeMention(strings.Join(words[:size], " ")); name != "" {
				return name
			}
		}
	}
	if m := regexp.MustCompile(`(?i)([\pL.]+(?:\s+[\pL.]+){0,4})\s+ke\s+dao\b`).FindStringSubmatch(text); len(m) > 1 {
		return resolveAssistantAssigneeMention(m[1])
	}
	return ""
}

func stripTaskAssignmentClause(text string) string {
	if fallbackTaskAssigneeFromText(text) == "" {
		return text
	}
	if index := regexp.MustCompile(`(?i)\b(?:assign|assing)(?:ed|ee|ing)?\s*(?:to\s*)?`).FindStringIndex(text); index != nil {
		return text[:index[0]]
	}
	if index := regexp.MustCompile(`(?i)[\pL.]+(?:\s+[\pL.]+){0,4}\s+ke\s+dao\b`).FindStringIndex(text); index != nil {
		return text[:index[0]]
	}
	return text
}

func fallbackTaskAssigneeFromText(text string) string {
	if assignee := fallbackAssigneeFromText(text); assignee != "" {
		return assignee
	}
	match := regexp.MustCompile(`(?i)\b(?:assign|assing)(?:ed|ee|ing)?\s*(?:to\s*)?(it\s*team)\b`).FindStringSubmatch(text)
	if len(match) > 1 {
		return usecase.DefaultTaskAssignee
	}
	// In Task chat, a unique IT Team name fragment is an assignee even when
	// the user does not type the word "assign". The later IT Team mention is
	// the assignee; an earlier person remains the subject of the task.
	text = regexp.MustCompile(`(?i)\b(?:given\s*by|requested\s*by|task\s*creator)\s*[:=]?\s*[\pL.]+(?:\s+[\pL.]+){0,3}`).ReplaceAllString(text, " ")
	return lastAssistantAssigneeMention(text)
}

func lastAssistantAssigneeMention(text string) string {
	tokens := assistantNameTokens(text)
	lastName, lastEnd := "", -1
	for start := range tokens {
		for width := 1; width <= 3 && start+width <= len(tokens); width++ {
			if name := resolveTaskAssigneeMention(strings.Join(tokens[start:start+width], " ")); name != "" && name != usecase.DefaultTaskAssignee {
				if end := start + width; end >= lastEnd {
					lastName, lastEnd = name, end
				}
			}
		}
	}
	return lastName
}

func isTaskGreeting(text string) bool {
	value := strings.ToLower(strings.TrimSpace(text))
	value = strings.Trim(value, " .,!?:;\t\r\n")
	switch value {
	case "hi", "hello", "hey", "hii", "helo", "good morning", "good afternoon", "good evening", "salam", "assalamu alaikum", "assalamualaikum", "আসসালামু আলাইকুম", "হ্যালো", "হাই":
		return true
	default:
		return false
	}
}

func taskAssistantPromptSlot(text string) string {
	value := strings.ToLower(text)
	if strings.Contains(value, "who gave") || strings.Contains(value, "given by") || strings.Contains(value, "who requested") || strings.Contains(value, "task creator") {
		return "creator"
	}
	if strings.Contains(value, "what needs to be done") || strings.Contains(value, "task details") || strings.Contains(value, "describe the work") || strings.Contains(value, "what task") {
		return "description"
	}
	if strings.Contains(value, "assign to") || strings.Contains(value, "who should i assign") || strings.Contains(value, "assignee") || strings.Contains(value, "who to assign") {
		return "assignee"
	}
	if strings.Contains(value, "what needs to be done") || strings.Contains(value, "task details") || strings.Contains(value, "describe the work") || strings.Contains(value, "what task") || strings.Contains(value, "কী কাজ") || strings.Contains(value, "কি কাজ") {
		return "description"
	}
	return ""
}

func extractTaskCreator(text string) string {
	match := regexp.MustCompile(`(?i)(?:given\s*by|requested\s*by|task\s*creator)\s*[:=]?\s*(.+)`).FindStringSubmatch(text)
	if len(match) < 2 {
		return ""
	}
	name := regexp.MustCompile(`(?i)\b(?:task\s*details|description|assign(?:ed|ee|ing)?\s*(?:to)?|priority|due\s*date)\b.*$`).ReplaceAllString(match[1], "")
	if index := strings.IndexAny(name, ",;\n\""); index >= 0 {
		name = name[:index]
	}
	for index := 0; index+1 < len(name); index++ {
		if name[index] != '.' || name[index+1] != ' ' {
			continue
		}
		words := strings.Fields(name[:index])
		if len(words) == 0 {
			continue
		}
		abbreviation := strings.ToLower(strings.Trim(words[len(words)-1], "."))
		if abbreviation == "md" || abbreviation == "mr" || abbreviation == "mrs" || abbreviation == "ms" || abbreviation == "dr" {
			continue
		}
		name = name[:index]
		break
	}
	name = strings.TrimSpace(strings.Trim(name, " .,:;\t\r\n\"'"))
	if isTaskGreeting(name) || len([]rune(name)) > 100 {
		return ""
	}
	return name
}

func extractInlineTaskCreator(text string) (string, string) {
	// Accept a known team member as the leading creator without requiring a
	// "Given by:" label. Unknown leading words stay part of the free-form task.
	text = strings.TrimSpace(text)
	creatorNames := append([]string(nil), assistantAssignees...)
	sort.Slice(creatorNames, func(i, j int) bool { return len(creatorNames[i]) > len(creatorNames[j]) })
	for _, name := range creatorNames {
		if len(text) < len(name) || !strings.EqualFold(text[:len(name)], name) {
			continue
		}
		remainder := text[len(name):]
		if remainder != "" {
			first, _ := utf8.DecodeRuneInString(remainder)
			if unicode.IsLetter(first) || unicode.IsNumber(first) {
				continue
			}
			remainder = regexp.MustCompile(`(?i)^(?:-er|er|r|'s|’s)\s*`).ReplaceAllString(remainder, "")
		}
		remainder = strings.TrimSpace(remainder)
		remainder = regexp.MustCompile(`(?i)^(?:-er|er|r|'s|’s)\s+`).ReplaceAllString(remainder, "")
		return name, cleanTaskDescription(remainder, "")
	}
	return "", ""
}

func removeTaskCreatorMarker(text, creator string) string {
	if creator == "" {
		return text
	}
	pattern := `(?i)(?:given\s*by|requested\s*by|task\s*creator)\s*[:=]?\s*` + regexp.QuoteMeta(creator)
	return regexp.MustCompile(pattern).ReplaceAllString(text, " ")
}

func cleanTaskDescription(text, creator string) string {
	text = removeTaskCreatorMarker(text, creator)
	text = strings.TrimLeft(text, " \t\r\n.,:;")
	text = regexp.MustCompile(`(?i)^\s*(?:task\s*details|description|work)\s*[:=]\s*`).ReplaceAllString(text, "")
	text = stripTaskAssignmentClause(text)
	text = regexp.MustCompile(`(?i)\b(?:priority|due\s*date)\s*[:=]?.*$`).ReplaceAllString(text, " ")
	return strings.TrimSpace(strings.Trim(text, " \t\r\n.,:;\"'"))
}

// fallbackTaskDetails only fills task fields from explicit user input or a
// direct answer to the assistant's current question. AI output is not evidence
// that the user supplied a required field.
func fallbackTaskDetails(messages []groqapi.Message, selectedAssignee string, employees []domain.Employee) groqapi.TaskDetails {
	var userText strings.Builder
	createdBy, description := "", ""
	askedSlot := ""
	promptAssignee := ""
	for _, message := range messages {
		content := strings.TrimSpace(message.Content)
		if message.Role == "assistant" {
			if slot := taskAssistantPromptSlot(content); slot != "" {
				askedSlot = slot
			}
			continue
		}
		if message.Role != "user" {
			continue
		}
		slot := askedSlot
		askedSlot = ""
		userText.WriteByte(' ')
		userText.WriteString(content)
		if isTaskGreeting(content) {
			continue
		}

		creator := extractTaskCreator(content)
		inlineDescription := ""
		creatorWasBareAnswer := false
		if creator == "" && slot == "creator" {
			creator, inlineDescription = extractInlineTaskCreator(content)
			creatorWasBareAnswer = creator != "" && inlineDescription == ""
			if creator == "" && inlineDescription == "" {
				creator = resolveAssistantAssigneeMention(content)
				creatorWasBareAnswer = creator != ""
			}
		}
		if slot == "assignee" {
			promptAssignee = resolveTaskAssigneeMention(content)
		}
		if creator != "" {
			createdBy = creator
		}

		if inlineDescription != "" {
			description = inlineDescription
		} else if marker := regexp.MustCompile(`(?i)(?:task\s*details|description|work)\s*[:=]\s*(.*)`).FindStringSubmatch(content); len(marker) > 1 {
			description = cleanTaskDescription(marker[1], "")
		} else if slot == "description" {
			description = cleanTaskDescription(content, creator)
		} else if slot == "assignee" {
			// Assignee-only answers must not replace the task description.
		} else if creator != "" && !creatorWasBareAnswer {
			// Free-form task descriptions remain unrestricted. Remove only the
			// creator and explicit assignment metadata around the user's text.
			desc := cleanTaskDescription(content, creator)
			if desc != "" {
				description = desc
			}
		} else if creator == "" {
			// Given by is optional. Preserve free-form task details and let the
			// task service supply its configured default creator.
			desc := cleanTaskDescription(content, "")
			if desc != "" {
				description = desc
			}
		}
	}

	assignee := resolveTaskAssigneeMention(selectedAssignee)
	if assignee == "" {
		assignee = fallbackAssigneeFromText(userText.String())
	}
	if assignee == "" {
		assignee = fallbackTaskAssigneeAfterFirstPerson(userText.String(), employees)
	}
	if assignee == "" {
		assignee = promptAssignee
	}
	description = strings.TrimSpace(description)
	title := description
	if len([]rune(title)) > 160 {
		title = string([]rune(title)[:160])
	}
	return groqapi.TaskDetails{Title: title, Description: description, CreatedBy: createdBy, Assignee: assignee, Priority: "medium"}
}

func fallbackTaskAssigneeAfterFirstPerson(text string, employees []domain.Employee) string {
	text = regexp.MustCompile(`(?i)\b(?:given\s*by|requested\s*by|task\s*creator)\s*[:=]?\s*[\pL.]+(?:\s+[\pL.]+){0,3}`).ReplaceAllString(text, " ")
	firstPersonIndex := len(text) + 1
	for _, employee := range employees {
		name := strings.TrimSpace(employee.Name)
		if name == "" {
			continue
		}
		if index := strings.Index(strings.ToLower(text), strings.ToLower(name)); index >= 0 && index < firstPersonIndex {
			firstPersonIndex = index
		}
	}

	wordPattern := regexp.MustCompile(`(?i)[\pL\pN]+`)
	wordSpans := wordPattern.FindAllStringIndex(text, -1)
	tokens := make([]string, len(wordSpans))
	for index, span := range wordSpans {
		tokens[index] = text[span[0]:span[1]]
	}
	type assigneeMention struct {
		name  string
		start int
		end   int
	}
	mentions := make([]assigneeMention, 0)
	for start := range tokens {
		for width := 1; width <= 3 && start+width <= len(tokens); width++ {
			name := resolveTaskAssigneeMention(strings.Join(tokens[start:start+width], " "))
			if name == "" || name == usecase.DefaultTaskAssignee {
				continue
			}
			span := assigneeMention{name: name, start: wordSpans[start][0], end: wordSpans[start+width-1][1]}
			mentions = append(mentions, span)
			if span.start < firstPersonIndex {
				firstPersonIndex = span.start
			}
		}
	}
	assignee := ""
	lastMentionEnd := -1
	for _, mention := range mentions {
		if mention.start > firstPersonIndex && mention.end >= lastMentionEnd {
			assignee = mention.name
			lastMentionEnd = mention.end
		}
	}
	return assignee
}

func relevantAssistantEmployees(messages []groqapi.Message, employees []domain.Employee, limit int) []domain.Employee {
	if limit <= 0 || len(employees) == 0 {
		return nil
	}
	var queryBuilder strings.Builder
	for _, message := range messages {
		if strings.EqualFold(message.Role, "user") {
			queryBuilder.WriteByte(' ')
			queryBuilder.WriteString(strings.ToLower(message.Content))
		}
	}
	query := queryBuilder.String()
	queryTokens := assistantNameTokens(query)
	if len(queryTokens) == 0 {
		return nil
	}
	type rankedEmployee struct {
		employee domain.Employee
		score    float64
	}
	ranked := make([]rankedEmployee, 0)
	for _, employee := range employees {
		name := strings.TrimSpace(employee.Name)
		if name == "" {
			continue
		}
		if strings.Contains(query, normalizeAssistantValue(name)) {
			ranked = append(ranked, rankedEmployee{employee: employee, score: 2})
			continue
		}
		var tokenScores []float64
		for _, nameToken := range assistantNameTokens(name) {
			if len([]rune(nameToken)) < 3 || nameToken == "mohd" || nameToken == "md" {
				continue
			}
			best := 0.0
			for _, queryToken := range queryTokens {
				if len([]rune(queryToken)) < 3 {
					continue
				}
				if score := assistantTokenSimilarity(nameToken, queryToken); score > best {
					best = score
				}
			}
			if best >= 0.72 {
				tokenScores = append(tokenScores, best)
			}
		}
		if len(tokenScores) == 0 {
			continue
		}
		sort.Sort(sort.Reverse(sort.Float64Slice(tokenScores)))
		score := tokenScores[0]
		if len(tokenScores) > 1 {
			score = (tokenScores[0] + tokenScores[1]) / 2
		}
		ranked = append(ranked, rankedEmployee{employee: employee, score: score})
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].score == ranked[j].score {
			return ranked[i].employee.Name < ranked[j].employee.Name
		}
		return ranked[i].score > ranked[j].score
	})
	if len(ranked) > limit {
		ranked = ranked[:limit]
	}
	result := make([]domain.Employee, 0, len(ranked))
	for _, candidate := range ranked {
		result = append(result, candidate.employee)
	}
	return result
}

func assistantNameTokens(value string) []string {
	return strings.FieldsFunc(strings.ToLower(value), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
}

func assistantTokenSimilarity(left, right string) float64 {
	leftRunes, rightRunes := []rune(left), []rune(right)
	maxLen := len(leftRunes)
	if len(rightRunes) > maxLen {
		maxLen = len(rightRunes)
	}
	if maxLen == 0 {
		return 0
	}
	previous := make([]int, len(rightRunes)+1)
	for j := range previous {
		previous[j] = j
	}
	for i, leftRune := range leftRunes {
		current := make([]int, len(rightRunes)+1)
		current[0] = i + 1
		for j, rightRune := range rightRunes {
			cost := 0
			if leftRune != rightRune {
				cost = 1
			}
			current[j+1] = min(current[j]+1, previous[j+1]+1, previous[j]+cost)
		}
		previous = current
	}
	return 1 - float64(previous[len(rightRunes)])/float64(maxLen)
}

func (h *Handler) assistantChat(c *gin.Context) {
	if !h.allowAssistantRequest(c.Request.Context(), "assistant:"+c.ClientIP(), time.Now()) {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many requests. Please try again in one minute."})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 20<<10)
	var request assistantChatRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid assistant request"})
		return
	}
	if len(request.Messages) == 0 || len(request.Messages) > 12 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "send between 1 and 12 messages"})
		return
	}
	contentLength := 0
	for i, message := range request.Messages {
		message.Role = strings.ToLower(strings.TrimSpace(message.Role))
		if message.Role != "user" && message.Role != "assistant" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid conversation role"})
			return
		}
		message.Content = strings.TrimSpace(message.Content)
		message.Content = normalizeAssistantBanglish(message.Content)
		if message.Content == "" || len([]rune(message.Content)) > 1200 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "each message must contain 1 to 1200 characters"})
			return
		}
		contentLength += len(message.Content)
		request.Messages[i] = message
	}
	if contentLength > 6000 || request.Messages[len(request.Messages)-1].Role != "user" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "conversation is too long or does not end with a user message"})
		return
	}
	employeeCandidates := relevantAssistantEmployees(request.Messages, h.tickets.ListEmployees(), 8)
	assigneeNames := h.assistantTeamNames(c.Request.Context())
	var details groqapi.TicketDetails
	if h.assistant.Enabled() {
		var err error
		details, err = h.assistant.ExtractTicket(c.Request.Context(), request.Messages, employeeCandidates, assigneeNames)
		if err != nil {
			log.Printf("assistant extraction failed; using programming fallback: %v", err)
		}
	}
	fallback := fallbackTicketDetails(request.Messages, h.tickets.ListEmployees(), assigneeNames)
	if fallback.Assignee == "" {
		var userText strings.Builder
		for _, message := range request.Messages {
			if message.Role == "user" && !strings.HasPrefix(strings.ToLower(message.Content), "employee selected by user:") {
				userText.WriteByte(' ')
				userText.WriteString(message.Content)
			}
		}
		assigneeText := userText.String()
		if fallback.EmployeeName != "" {
			if index := strings.Index(strings.ToLower(assigneeText), strings.ToLower(fallback.EmployeeName)); index >= 0 {
				assigneeText = assigneeText[:index] + assigneeText[index+len(fallback.EmployeeName):]
			}
		}
		fallback.Assignee = lastAssistantAssigneeMentionFrom(assigneeText, assigneeNames)
	}
	if fallback.EmployeeName != "" {
		details.EmployeeName = fallback.EmployeeName
	}
	if details.Problem == "" {
		details.Problem = fallback.Problem
	}
	if fallback.Assignee != "" {
		details.Assignee = fallback.Assignee
	}
	details.EmployeeName = strings.TrimSpace(details.EmployeeName)
	details.Problem = strings.TrimSpace(details.Problem)
	details.Assignee = strings.TrimSpace(details.Assignee)
	if details.Assignee != "" {
		details.Assignee = resolveAssistantAssigneeFrom(details.Assignee, assigneeNames)
	}
	if len([]rune(details.Problem)) > 2000 {
		c.JSON(http.StatusOK, gin.H{"reply": "Shorten the problem description to 2,000 characters or fewer."})
		return
	}
	if len([]rune(details.Assignee)) > 100 {
		c.JSON(http.StatusOK, gin.H{"reply": "Shorten the assignee name to 100 characters or fewer."})
		return
	}
	selectedAssignee := strings.TrimSpace(request.SelectedAssignee)
	if selectedAssignee != "" {
		details.Assignee = resolveAssistantAssigneeFrom(selectedAssignee, assigneeNames)
		if details.Assignee == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "selected assignee is invalid; choose an IT Team member"})
			return
		}
	} else {
		// Never let model inference assign the first person mentioned. Only an
		// explicit assignment or a later IT Team name in the user's text can
		// become the assignee.
		assignee := fallback.Assignee
		if assignee == "" {
			var userText strings.Builder
			for _, message := range request.Messages {
				if message.Role == "user" && !strings.HasPrefix(strings.ToLower(message.Content), "employee selected by user:") {
					userText.WriteByte(' ')
					userText.WriteString(message.Content)
				}
			}
			assigneeText := userText.String()
			if details.EmployeeName != "" {
				if index := strings.Index(strings.ToLower(assigneeText), strings.ToLower(details.EmployeeName)); index >= 0 {
					assigneeText = assigneeText[:index] + assigneeText[index+len(details.EmployeeName):]
				}
			}
			assignee = lastAssistantAssigneeMentionFrom(assigneeText, assigneeNames)
		}
		if assignee != "" {
			details.Assignee = resolveAssistantAssigneeFrom(assignee, assigneeNames)
		} else {
			details.Assignee = ""
		}
	}
	if details.Problem == "" {
		reply := "Please describe the problem in a little more detail."
		if details.EmployeeName == "" {
			reply = "Which employee needs help, and what is the problem? Include the employee's full name."
		}
		c.JSON(http.StatusOK, gin.H{"reply": reply})
		return
	}
	var employee domain.Employee
	if employeeID := strings.TrimSpace(request.SelectedEmployeeID); employeeID != "" {
		matches := h.tickets.SearchEmployees(employeeID, usecase.MaxSearchResults)
		for _, match := range matches {
			if strings.EqualFold(strings.TrimSpace(match.EmployeeID), employeeID) {
				employee = match
				break
			}
		}
		if employee.EmployeeID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "selected employee is invalid; choose again"})
			return
		}
	} else {
		if details.EmployeeName == "" {
			c.JSON(http.StatusOK, gin.H{"reply": "Which employee is this ticket for? Enter the employee's full name."})
			return
		}
		matches := h.tickets.SearchEmployees(details.EmployeeName, usecase.MaxSearchResults)
		exact := findAssistantEmployeeMatches(details.EmployeeName, matches, usecase.MaxSearchResults)
		if len(exact) == 0 {
			exact = findAssistantEmployeeMatches(details.EmployeeName, h.tickets.ListEmployees(), usecase.MaxSearchResults)
		}
		if len(exact) != 1 {
			if len(matches) == 0 {
				c.JSON(http.StatusOK, gin.H{"reply": fmt.Sprintf("No employee named “%s” was found. Enter the full name or employee ID.", details.EmployeeName)})
				return
			}
			options := make([]gin.H, 0, len(matches))
			for _, match := range matches {
				options = append(options, gin.H{"name": match.Name, "employee_id": match.EmployeeID, "department": match.Department})
			}
			c.JSON(http.StatusOK, gin.H{"reply": "Select the correct employee to create the ticket.", "matches": options})
			return
		}
		employee = exact[0]
	}
	if details.Problem == "" {
		c.JSON(http.StatusOK, gin.H{"reply": "Please describe the problem in a little more detail."})
		return
	}
	if details.Assignee == "" {
		c.JSON(http.StatusOK, gin.H{"reply": "I understand the problem. Choose an active team member to assign it to.", "needs_assignee": true})
		return
	}
	ticket, emailQueued, err := h.tickets.Create(c.Request.Context(), usecase.CreateTicketInput{
		Name: employee.Name, EmployeeID: employee.EmployeeID, Status: domain.StatusPending,
		Problem: details.Problem, CreatedBy: currentCreatorName(c), AssignedTo: details.Assignee,
	})
	if err != nil {
		h.writeCreateError(c, err)
		return
	}
	h.recordWorkActivity(c, "ticket", ticket.ID, "created", "Ticket created for "+ticket.EmployeeName)
	reply := fmt.Sprintf("Pending ticket %s was created.", ticket.TicketNumber)
	if ticket.AssignedTo != "" {
		reply += " Assignee: " + ticket.AssignedTo + "."
	}
	h.notifyTicketEvent(c.Request.Context(), ticket, "created", ticket.EmployeeName+": "+ticket.Problem+" · Assigned to: "+ticket.AssignedTo)
	c.JSON(http.StatusCreated, gin.H{"reply": reply, "ticket": toView(ticket, emailQueued), "created": true})
}

func (h *Handler) assistantTaskChat(c *gin.Context) {
	if h.tasks == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Task service is unavailable"})
		return
	}
	if !h.allowAssistantRequest(c.Request.Context(), "assistant:"+c.ClientIP(), time.Now()) {
		c.Header("Retry-After", "60")
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Task assistant is busy. Please wait a minute and try again."})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 20<<10)
	var request assistantChatRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task assistant request"})
		return
	}
	if len(request.Messages) == 0 || len(request.Messages) > 12 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "send between 1 and 12 messages"})
		return
	}
	contentLength := 0
	for i, message := range request.Messages {
		message.Role = strings.ToLower(strings.TrimSpace(message.Role))
		message.Content = strings.TrimSpace(message.Content)
		message.Content = normalizeAssistantBanglish(message.Content)
		if (message.Role != "user" && message.Role != "assistant") || message.Content == "" || len([]rune(message.Content)) > 1200 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "each message must have a valid role and 1 to 1200 characters"})
			return
		}
		contentLength += len(message.Content)
		request.Messages[i] = message
	}
	if contentLength > 6000 || request.Messages[len(request.Messages)-1].Role != "user" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "conversation is too long or does not end with a user message"})
		return
	}
	assigneeNames := h.assistantTeamNames(c.Request.Context())
	fallback := fallbackTaskDetails(request.Messages, request.SelectedAssignee, h.tickets.ListEmployees())
	if fallback.Assignee == "" {
		var userText strings.Builder
		for _, message := range request.Messages {
			if message.Role == "user" {
				userText.WriteByte(' ')
				userText.WriteString(message.Content)
			}
		}
		fallback.Assignee = lastAssistantAssigneeMentionFrom(userText.String(), assigneeNames)
	}
	if fallback.CreatedBy == "" {
		fallback.CreatedBy = usecase.DefaultTaskCreator
	}
	if fallback.Description == "" {
		c.JSON(http.StatusOK, gin.H{"reply": "What needs to be done? Please describe the task details."})
		return
	}
	if len([]rune(fallback.Description)) > 2000 {
		c.JSON(http.StatusOK, gin.H{"reply": "Please keep the task description under 2,000 characters."})
		return
	}
	var details groqapi.TaskDetails
	if h.assistant.Enabled() {
		var err error
		details, err = h.assistant.ExtractTask(c.Request.Context(), request.Messages, assigneeNames)
		if err != nil {
			log.Printf("task assistant extraction failed; using programming fallback: %v", err)
		}
	}
	if details.Title == "" {
		details.Title = fallback.Title
	}
	if details.Description == "" {
		details.Description = fallback.Description
	}
	if details.CreatedBy == "" {
		details.CreatedBy = fallback.CreatedBy
	}
	if details.Assignee == "" {
		details.Assignee = fallback.Assignee
	}
	details.Title = strings.TrimSpace(details.Title)
	details.Description = strings.TrimSpace(details.Description)
	details.CreatedBy = strings.TrimSpace(details.CreatedBy)
	details.Assignee = strings.TrimSpace(details.Assignee)
	if details.Assignee != "" {
		details.Assignee = resolveAssistantAssigneeFrom(details.Assignee, assigneeNames)
	}
	details.Priority = "medium"
	details.DueDate = ""
	// Task creation attribution always comes from the authenticated account.
	details.Title = fallback.Title
	details.Description = fallback.Description
	details.CreatedBy = currentCreatorName(c)
	selected := strings.TrimSpace(request.SelectedAssignee)
	assignee := resolveAssistantAssigneeFrom(selected, assigneeNames)
	if selected != "" && assignee == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "selected assignee is invalid; choose an IT Team member or IT Team"})
		return
	}
	if assignee == "" {
		assignee = resolveAssistantAssigneeFrom(fallback.Assignee, assigneeNames)
	}
	if assignee == "" {
		assignee = usecase.DefaultTaskAssignee
	}
	details.Assignee = assignee
	if len([]rune(details.CreatedBy)) > 256 {
		c.JSON(http.StatusOK, gin.H{"reply": "Your account display name exceeds 256 characters. Shorten it in the admin panel."})
		return
	}
	if details.Description == "" {
		details.Description = details.Title
	}
	if details.Description == "" {
		c.JSON(http.StatusOK, gin.H{"reply": "Now describe the work that needs to be done in the task."})
		return
	}
	if len([]rune(details.Description)) > 2000 {
		c.JSON(http.StatusOK, gin.H{"reply": "Shorten the task description to 2,000 characters or fewer."})
		return
	}
	if details.Title == "" {
		details.Title = strings.TrimSpace(strings.SplitN(details.Description, ".", 2)[0])
		if len([]rune(details.Title)) > 160 {
			details.Title = string([]rune(details.Title)[:160])
		}
	}
	if details.Assignee == "" {
		details.Assignee = usecase.DefaultTaskAssignee
	}
	if len([]rune(details.Title)) > 160 {
		c.JSON(http.StatusOK, gin.H{"reply": "Shorten the task title to 160 characters or fewer."})
		return
	}
	task, err := h.tasks.Create(c.Request.Context(), usecase.CreateTaskInput{
		Title: details.Title, Description: details.Description, CreatedBy: currentCreatorName(c),
		AssignedTo: details.Assignee, Priority: details.Priority, DueDate: details.DueDate,
	})
	if err != nil {
		log.Printf("task assistant save failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create task"})
		return
	}
	h.recordWorkActivity(c, "task", task.ID, "created", "Task created: "+task.Title)
	h.notifyTaskEvent(c.Request.Context(), task, "created", task.Title+" · Given by: "+task.CreatedBy+" · Assigned to: "+task.AssignedTo)
	reply := fmt.Sprintf("Task TSK-%06d created.", task.ID)
	if task.AssignedTo != "" {
		reply += " Assigned to " + task.AssignedTo + "."
	}
	c.JSON(http.StatusCreated, gin.H{"reply": reply, "task": toTaskView(task), "created": true})
}

func (h *Handler) allowAssistantRequest(ctx context.Context, requestKey string, now time.Time) bool {
	if h.rateLimiter != nil {
		allowed, err := h.rateLimiter.Allow(ctx, requestKey, 15, time.Minute, now)
		if err != nil {
			log.Printf("assistant rate limit store failed: %v", err)
			return false
		}
		return allowed
	}
	h.assistantMu.Lock()
	defer h.assistantMu.Unlock()
	if h.assistantRates == nil {
		h.assistantRates = make(map[string]assistantRateEntry)
	}
	if h.assistantLastCleanup.IsZero() || now.Sub(h.assistantLastCleanup) >= rateLimitCleanupInterval {
		for ip, entry := range h.assistantRates {
			if now.Sub(entry.window) > 2*time.Minute {
				delete(h.assistantRates, ip)
			}
		}
		h.assistantLastCleanup = now
	}
	if _, exists := h.assistantRates[requestKey]; !exists && len(h.assistantRates) >= maxRateLimitEntries {
		evictOldestAssistantRateEntry(h.assistantRates)
	}
	entry := h.assistantRates[requestKey]
	if now.Sub(entry.window) >= time.Minute || entry.window.IsZero() {
		entry = assistantRateEntry{window: now}
	}
	if entry.count >= 15 {
		return false
	}
	entry.count++
	h.assistantRates[requestKey] = entry
	return true
}

func evictOldestAssistantRateEntry(entries map[string]assistantRateEntry) {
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

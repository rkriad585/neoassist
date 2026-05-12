package help

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	aliasapp "neoassist/internal/app/alias"
	snippetapp "neoassist/internal/app/snippet"
	"neoassist/internal/platform"
)

type Response struct {
	Query             string
	Title             string
	Summary           string
	Details           [][2]string
	KeyPoints         []string
	SuggestedCommands []string
	RelatedTopics     []string
}

type topic struct {
	Aliases  []string
	Keywords []string
	Response Response
}

type commandDoc struct {
	Name            string
	Aliases         []string
	Summary         string
	OperationalTips []string
	Examples        []string
	RelatedTopics   []string
}

type aliasSource interface {
	Get(ctx context.Context, name string) (aliasapp.Record, error)
	List(ctx context.Context) ([]aliasapp.Record, error)
}

type snippetSource interface {
	Get(ctx context.Context, name string) (snippetapp.Record, error)
	List(ctx context.Context) ([]snippetapp.Record, error)
}

type commandInspector interface {
	Inspect(ctx context.Context, name string) (platform.CommandInspection, error)
	Candidates(ctx context.Context) ([]string, error)
}

type Service struct {
	shell     string
	topics    []topic
	commands  map[string]commandDoc
	aliases   aliasSource
	snippets  snippetSource
	inspector commandInspector
}

type SearchResult struct {
	Kind    string
	Name    string
	Summary string
	Score   int
}

type suggestion struct {
	Name    string
	Kind    string
	Summary string
	Score   int
}

func NewService(shell string, aliases aliasSource, snippets snippetSource, inspector commandInspector) *Service {
	if inspector == nil {
		inspector = platform.NewCommandInspector(shell)
	}

	return &Service{
		shell:     shell,
		topics:    defaultTopics(),
		commands:  indexCommandDocs(defaultCommandDocs()),
		aliases:   aliases,
		snippets:  snippets,
		inspector: inspector,
	}
}

func (s *Service) Lookup(query string) Response {
	return s.LookupContext(context.Background(), query)
}

func (s *Service) LookupContext(ctx context.Context, query string) Response {
	rawQuery := strings.TrimSpace(query)
	if rawQuery == "" {
		return Response{
			Title:   "NeoAssist command guidance",
			Summary: "Provide a command, alias, snippet, error, or troubleshooting topic and NeoAssist will explain what it is and what to do next.",
			KeyPoints: []string{
				"Use `neoassist help \"git merge conflict\"` for troubleshooting topics.",
				"Use `neoassist help pwd` or `neoassist help ffmpeg` for command-aware guidance tied to the current shell.",
				"Use `neoassist explain logs.txt` to analyze actual logs or pasted terminal output.",
			},
			SuggestedCommands: []string{
				"neoassist help pwd",
				"neoassist help ffmpeg",
				"neoassist explain logs.txt",
			},
		}
	}

	if response, ok := s.matchExactTopic(rawQuery); ok {
		return response
	}
	if response, ok := s.matchSavedAlias(ctx, rawQuery); ok {
		return response
	}
	if response, ok := s.matchSavedSnippet(ctx, rawQuery); ok {
		return response
	}

	if response, score, ok := s.matchFuzzyTopic(rawQuery); ok && shouldPreferTopic(rawQuery, score) {
		return response
	}

	token := firstToken(rawQuery)
	inspection, inspectErr := s.inspector.Inspect(ctx, token)
	if inspectErr != nil {
		if fallback, ok := s.fallbackInspection(token); ok {
			inspection = fallback
			inspectErr = nil
		}
	}
	doc, hasDoc := s.commandDoc(token)
	if inspectErr == nil || hasDoc {
		return s.commandResponse(rawQuery, token, inspection, inspectErr == nil, doc, hasDoc)
	}

	if response, ok := s.notFoundResponse(ctx, rawQuery, token); ok {
		return response
	}

	if response, _, ok := s.matchFuzzyTopic(rawQuery); ok {
		return response
	}

	return Response{
		Query:   rawQuery,
		Title:   fmt.Sprintf("Command or topic %q was not recognized", rawQuery),
		Summary: "NeoAssist could not match the query to a known topic, saved workflow, or command visible in the current shell session.",
		Details: [][2]string{
			{"Shell", firstNonEmpty(s.shell, platform.DefaultShellForOS())},
			{"Query", rawQuery},
		},
		KeyPoints: []string{
			"Check the spelling of the command or topic first.",
			"If you meant a real terminal error, run `neoassist explain` with the raw output instead of `help`.",
			"If the command should exist locally, verify PATH and shell aliases with the discovery commands below.",
		},
		SuggestedCommands: s.discoveryCommands(token),
		RelatedTopics:     []string{"command not found", "permission denied", "shell profile"},
	}
}

func (s *Service) Search(query string, limit int) []SearchResult {
	normalized := normalize(query)
	results := make([]SearchResult, 0)
	seen := make(map[string]struct{})

	for _, item := range s.topics {
		score := 0
		for _, alias := range item.Aliases {
			normalizedAlias := normalize(alias)
			switch {
			case normalized != "" && normalized == normalizedAlias:
				score = max(score, 12)
			case normalized != "" && strings.Contains(normalizedAlias, normalized):
				score = max(score, 8)
			case normalized != "" && strings.Contains(normalized, normalizedAlias):
				score = max(score, 6)
			}
		}
		score += scoreTopic(normalized, item)
		if normalized == "" {
			score = max(score, 1)
		}
		if score == 0 {
			continue
		}

		key := "topic:" + item.Response.Title
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		results = append(results, SearchResult{
			Kind:    "help",
			Name:    item.Response.Title,
			Summary: item.Response.Summary,
			Score:   score,
		})
	}

	for _, doc := range s.commands {
		key := "command:" + strings.ToLower(doc.Name)
		if _, ok := seen[key]; ok {
			continue
		}

		score := 0
		normalizedName := normalize(doc.Name)
		switch {
		case normalized != "" && normalizedName == normalized:
			score = 10
		case normalized != "" && strings.Contains(normalizedName, normalized):
			score = 7
		case normalized != "" && strings.Contains(normalize(doc.Summary), normalized):
			score = 5
		case normalized == "":
			score = 1
		}
		if score == 0 {
			continue
		}
		seen[key] = struct{}{}
		results = append(results, SearchResult{
			Kind:    "command",
			Name:    doc.Name,
			Summary: doc.Summary,
			Score:   score,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Score == results[j].Score {
			if results[i].Kind == results[j].Kind {
				return results[i].Name < results[j].Name
			}
			return results[i].Kind < results[j].Kind
		}
		return results[i].Score > results[j].Score
	})

	if limit > 0 && len(results) > limit {
		return results[:limit]
	}
	return results
}

func (s *Service) matchExactTopic(query string) (Response, bool) {
	normalized := normalize(query)
	for _, item := range s.topics {
		for _, alias := range item.Aliases {
			if normalized == normalize(alias) {
				return attachQuery(item.Response, query), true
			}
		}
	}
	return Response{}, false
}

func (s *Service) matchFuzzyTopic(query string) (Response, int, bool) {
	normalized := normalize(query)
	var best topic
	bestScore := 0
	for _, item := range s.topics {
		score := scoreTopic(normalized, item)
		if score > bestScore {
			best = item
			bestScore = score
		}
	}
	if bestScore >= 2 {
		return attachQuery(best.Response, query), bestScore, true
	}
	return Response{}, 0, false
}

func (s *Service) matchSavedAlias(ctx context.Context, query string) (Response, bool) {
	if s.aliases == nil {
		return Response{}, false
	}
	record, err := s.aliases.Get(ctx, query)
	if err != nil || strings.TrimSpace(record.Name) == "" {
		return Response{}, false
	}

	keyPoints := []string{
		fmt.Sprintf("Saved NeoAssist alias `%s` will execute `%s` in the configured shell.", record.Name, record.Command),
		"Use `neoassist alias run " + record.Name + "` to execute it with shell-safe argument expansion.",
	}
	if record.Description != "" {
		keyPoints = append([]string{"Description: " + record.Description}, keyPoints...)
	}

	return Response{
		Query:   query,
		Title:   fmt.Sprintf("Alias %s", record.Name),
		Summary: "NeoAssist found a saved alias with this name in the local SQLite store.",
		Details: [][2]string{
			{"Type", "neoassist alias"},
			{"Name", record.Name},
			{"Command", record.Command},
		},
		KeyPoints: keyPoints,
		SuggestedCommands: []string{
			"neoassist alias show " + record.Name,
			"neoassist alias run " + record.Name,
			"neoassist alias search " + record.Name,
		},
		RelatedTopics: []string{"snippet manager", "command history", "shell integration"},
	}, true
}

func (s *Service) matchSavedSnippet(ctx context.Context, query string) (Response, bool) {
	if s.snippets == nil {
		return Response{}, false
	}
	record, err := s.snippets.Get(ctx, query)
	if err != nil || strings.TrimSpace(record.Name) == "" {
		return Response{}, false
	}

	keyPoints := []string{
		fmt.Sprintf("Saved NeoAssist snippet `%s` expands to `%s`.", record.Name, compact(record.Body, 92)),
		"Use `neoassist snippet run " + record.Name + "` to execute it with shell-safe argument expansion.",
	}
	if record.Description != "" {
		keyPoints = append([]string{"Description: " + record.Description}, keyPoints...)
	}
	if record.Tags != "" {
		keyPoints = append(keyPoints, "Tags: "+record.Tags)
	}

	return Response{
		Query:   query,
		Title:   fmt.Sprintf("Snippet %s", record.Name),
		Summary: "NeoAssist found a saved snippet with this name in the local SQLite store.",
		Details: [][2]string{
			{"Type", "neoassist snippet"},
			{"Name", record.Name},
			{"Tags", record.Tags},
		},
		KeyPoints: keyPoints,
		SuggestedCommands: []string{
			"neoassist snippet show " + record.Name,
			"neoassist snippet run " + record.Name,
			"neoassist snippet search " + record.Name,
		},
		RelatedTopics: []string{"alias manager", "command history", "search"},
	}, true
}

func (s *Service) commandResponse(rawQuery, token string, inspection platform.CommandInspection, available bool, doc commandDoc, hasDoc bool) Response {
	title := token + " command guide"
	if available && inspection.Name != "" {
		title = token + " command guide"
	}

	details := [][2]string{{"Shell", firstNonEmpty(inspection.Shell, s.shell, platform.DefaultShellForOS())}}
	if available {
		details = append(details, [2]string{"Type", friendlyCommandKind(inspection.Kind)})
		if inspection.Definition != "" && inspection.Definition != inspection.Path {
			details = append(details, [2]string{"Resolves to", inspection.Definition})
		}
		if inspection.Path != "" {
			details = append(details, [2]string{"Path", inspection.Path})
		}
		if inspection.Source != "" {
			details = append(details, [2]string{"Source", inspection.Source})
		}
		if inspection.Version != "" {
			details = append(details, [2]string{"Version", inspection.Version})
		}
	} else {
		details = append(details, [2]string{"Availability", "not resolved in the current shell"})
	}

	summary := commandSummary(token, inspection, available, doc, hasDoc)

	keyPoints := make([]string, 0, 8)
	if rawQuery != token {
		keyPoints = append(keyPoints, fmt.Sprintf("Detected command shape: `%s`", rawQuery))
	}
	if !available && hasDoc {
		keyPoints = append(keyPoints, fmt.Sprintf("NeoAssist recognizes `%s`, but it was not resolved in the current shell. It may be missing from PATH or not installed on this machine.", token))
	}
	keyPoints = append(keyPoints, commandKeyPoints(token, inspection, available, doc, hasDoc)...)

	suggested := make([]string, 0, 8)
	if available {
		suggested = append(suggested, discoveryCommandsForInspection(token, inspection)...)
	} else {
		suggested = append(suggested, s.discoveryCommands(token)...)
	}
	if hasDoc {
		suggested = append(suggested, doc.Examples...)
	}

	related := []string{"command history", "error explanation"}
	if hasDoc && len(doc.RelatedTopics) > 0 {
		related = append(doc.RelatedTopics, related...)
	}

	return Response{
		Query:             rawQuery,
		Title:             title,
		Summary:           summary,
		Details:           dedupeDetails(details),
		KeyPoints:         dedupeStrings(keyPoints),
		SuggestedCommands: dedupeStrings(suggested),
		RelatedTopics:     dedupeStrings(related),
	}
}

func (s *Service) notFoundResponse(ctx context.Context, rawQuery, token string) (Response, bool) {
	suggestions := s.findSuggestions(ctx, rawQuery)
	if len(suggestions) == 0 {
		return Response{}, false
	}

	best := suggestions[0]
	summary := fmt.Sprintf("NeoAssist could not resolve `%s` in the current shell. The closest local match is `%s`.", token, best.Name)
	if best.Kind == "topic" {
		summary = fmt.Sprintf("NeoAssist could not resolve `%s` as a command. The closest troubleshooting topic is `%s`.", token, best.Name)
	}

	keyPoints := []string{
		fmt.Sprintf("`%s` is not currently resolvable in the active %s session.", token, firstNonEmpty(s.shell, platform.DefaultShellForOS())),
		"The spelling is likely off, or the intended tool is not installed or not on PATH.",
	}
	if best.Summary != "" {
		keyPoints = append(keyPoints, best.Summary)
	}

	commands := make([]string, 0, 6)
	switch best.Kind {
	case "alias":
		commands = append(commands, "neoassist alias show "+best.Name, "neoassist alias run "+best.Name)
	case "snippet":
		commands = append(commands, "neoassist snippet show "+best.Name, "neoassist snippet run "+best.Name)
	default:
		commands = append(commands, "neoassist help "+quoteIfNeeded(best.Name))
	}
	commands = append(commands, s.discoveryCommands(best.Name)...)

	related := make([]string, 0, len(suggestions))
	for _, item := range suggestions {
		related = append(related, item.Name)
	}

	return Response{
		Query:   rawQuery,
		Title:   fmt.Sprintf("Command %q was not found", token),
		Summary: summary,
		Details: [][2]string{
			{"Shell", firstNonEmpty(s.shell, platform.DefaultShellForOS())},
			{"Availability", "not resolved"},
		},
		KeyPoints:         dedupeStrings(keyPoints),
		SuggestedCommands: dedupeStrings(commands),
		RelatedTopics:     dedupeStrings(related),
	}, true
}

func (s *Service) findSuggestions(ctx context.Context, query string) []suggestion {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil
	}

	items := make([]suggestion, 0)
	seen := make(map[string]struct{})
	add := func(name, kind, summary string) {
		score := similarityScore(query, name)
		if score < 60 {
			return
		}
		key := strings.ToLower(kind + ":" + normalize(name))
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		items = append(items, suggestion{Name: name, Kind: kind, Summary: summary, Score: score})
	}

	for _, item := range s.topics {
		add(item.Response.Title, "topic", item.Response.Summary)
		for _, alias := range item.Aliases {
			add(alias, "topic", item.Response.Summary)
		}
	}

	commandSeen := make(map[string]struct{})
	for _, doc := range s.commands {
		key := strings.ToLower(doc.Name)
		if _, ok := commandSeen[key]; ok {
			continue
		}
		commandSeen[key] = struct{}{}
		add(doc.Name, "command", doc.Summary)
	}

	if s.aliases != nil {
		if aliases, err := s.aliases.List(ctx); err == nil {
			for _, item := range aliases {
				add(item.Name, "alias", item.Description)
			}
		}
	}
	if s.snippets != nil {
		if snippets, err := s.snippets.List(ctx); err == nil {
			for _, item := range snippets {
				add(item.Name, "snippet", item.Description)
			}
		}
	}
	if s.inspector != nil {
		if candidates, err := s.inspector.Candidates(ctx); err == nil {
			for _, candidate := range candidates {
				add(candidate, "command", "")
			}
		}
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Score == items[j].Score {
			return items[i].Name < items[j].Name
		}
		return items[i].Score > items[j].Score
	})
	if len(items) > 5 {
		return items[:5]
	}
	return items
}

func (s *Service) commandDoc(name string) (commandDoc, bool) {
	doc, ok := s.commands[strings.ToLower(strings.TrimSpace(name))]
	return doc, ok
}

func normalize(value string) string {
	replacer := strings.NewReplacer("-", " ", "_", " ", "\"", "", "'", "", "`", "")
	return strings.Join(strings.Fields(strings.ToLower(replacer.Replace(value))), " ")
}

func scoreTopic(query string, item topic) int {
	score := 0
	for _, keyword := range item.Keywords {
		if strings.Contains(query, normalize(keyword)) {
			score++
		}
	}
	return score
}

func similarityScore(query, candidate string) int {
	query = normalize(query)
	candidate = normalize(candidate)
	if query == "" || candidate == "" {
		return 0
	}
	switch {
	case query == candidate:
		return 100
	case strings.HasPrefix(candidate, query), strings.HasPrefix(query, candidate):
		return 92
	case strings.Contains(candidate, query), strings.Contains(query, candidate):
		return 80
	case containsAllTokens(candidate, query):
		return 74
	}

	distance := levenshtein(query, candidate)
	switch {
	case distance == 1:
		return 90
	case distance == 2:
		return 82
	case distance == 3 && len(query) >= 5:
		return 70
	default:
		return 0
	}
}

func containsAllTokens(value, query string) bool {
	for _, token := range strings.Fields(query) {
		if !strings.Contains(value, token) {
			return false
		}
	}
	return true
}

func levenshtein(left, right string) int {
	if left == right {
		return 0
	}
	if len(left) == 0 {
		return len(right)
	}
	if len(right) == 0 {
		return len(left)
	}

	previous := make([]int, len(right)+1)
	for j := range previous {
		previous[j] = j
	}

	for i := 1; i <= len(left); i++ {
		current := make([]int, len(right)+1)
		current[0] = i
		for j := 1; j <= len(right); j++ {
			cost := 0
			if left[i-1] != right[j-1] {
				cost = 1
			}
			current[j] = min3(
				current[j-1]+1,
				previous[j]+1,
				previous[j-1]+cost,
			)
		}
		previous = current
	}
	return previous[len(right)]
}

func commandSummary(token string, inspection platform.CommandInspection, available bool, doc commandDoc, hasDoc bool) string {
	if hasDoc && available {
		switch inspection.Kind {
		case "alias":
			return fmt.Sprintf("%s %s", doc.Summary, fmt.Sprintf("In this shell it currently resolves to `%s`.", inspection.Definition))
		case "application", "externalscript":
			return fmt.Sprintf("%s NeoAssist also resolved it on PATH.", doc.Summary)
		default:
			return doc.Summary
		}
	}
	if hasDoc && !available {
		return fmt.Sprintf("%s NeoAssist did not resolve `%s` in the current shell, so the tool may not be installed or on PATH here.", doc.Summary, token)
	}
	if !available {
		return fmt.Sprintf("NeoAssist could not resolve `%s` in the current shell session.", token)
	}

	switch inspection.Kind {
	case "alias":
		return fmt.Sprintf("%s is available as an alias in the current shell and resolves to `%s`.", token, inspection.Definition)
	case "builtin":
		return fmt.Sprintf("%s is available as a shell builtin in the current session.", token)
	case "cmdlet":
		return fmt.Sprintf("%s is available as a PowerShell cmdlet.", token)
	case "function":
		return fmt.Sprintf("%s is available as a shell function in the current session.", token)
	case "application", "externalscript":
		return fmt.Sprintf("%s is available as an executable command on PATH.", token)
	default:
		return fmt.Sprintf("%s is available in the current shell session.", token)
	}
}

func commandKeyPoints(token string, inspection platform.CommandInspection, available bool, doc commandDoc, hasDoc bool) []string {
	points := make([]string, 0, 8)
	if available {
		switch inspection.Kind {
		case "alias":
			points = append(points, fmt.Sprintf("The shell currently resolves `%s` as an alias to `%s`.", token, inspection.Definition))
		case "application", "externalscript":
			if inspection.Path != "" {
				points = append(points, fmt.Sprintf("The executable currently resolves to `%s`.", inspection.Path))
			}
		case "cmdlet":
			if inspection.Source != "" {
				points = append(points, fmt.Sprintf("PowerShell reports `%s` as a cmdlet from `%s`.", token, inspection.Source))
			}
		}
	}
	if hasDoc {
		points = append(points, doc.OperationalTips...)
	}
	if !hasDoc && available {
		points = append(points, genericCommandTips(token, inspection)...)
	}
	return points
}

func genericCommandTips(token string, inspection platform.CommandInspection) []string {
	switch inspection.Kind {
	case "alias":
		return []string{
			fmt.Sprintf("Inspect the full alias definition with `Get-Command %s` or `type -a %s`.", token, token),
			"Be careful when scripting around aliases because the same short name may mean different things across shells.",
		}
	case "application", "externalscript":
		return []string{
			fmt.Sprintf("Start with `%s --help` or `%s -h` to inspect its supported flags.", token, token),
			"Record the resolved executable path so you know which install the shell is actually using.",
		}
	case "cmdlet":
		return []string{
			fmt.Sprintf("Use `Get-Help %s -Detailed` for the built-in PowerShell help page.", token),
			"Pipe the cmdlet output into `Get-Member` when you need to inspect the object shape.",
		}
	default:
		return []string{
			"Confirm the command behavior in the current shell before baking it into scripts.",
			"Capture the exact command line you intend to reuse with `neoassist history add` if it becomes part of your workflow.",
		}
	}
}

func dedupeStrings(values []string) []string {
	seen := make(map[string]struct{})
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		key := strings.ToLower(value)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, value)
	}
	return out
}

func dedupeDetails(values [][2]string) [][2]string {
	seen := make(map[string]struct{})
	out := make([][2]string, 0, len(values))
	for _, value := range values {
		key := strings.ToLower(strings.TrimSpace(value[0]))
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, value)
	}
	return out
}

func compact(value string, limit int) string {
	value = strings.TrimSpace(strings.ReplaceAll(value, "\n", " "))
	if limit <= 0 || len(value) <= limit {
		return value
	}
	return value[:limit-3] + "..."
}

func attachQuery(response Response, query string) Response {
	response.Query = query
	return response
}

func firstToken(value string) string {
	parts := strings.Fields(strings.TrimSpace(value))
	if len(parts) == 0 {
		return ""
	}
	return parts[0]
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func quoteIfNeeded(value string) string {
	value = strings.TrimSpace(value)
	if strings.ContainsAny(value, " \t") {
		return `"` + value + `"`
	}
	return value
}

func friendlyCommandKind(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "alias":
		return "alias"
	case "builtin":
		return "shell builtin"
	case "cmdlet":
		return "PowerShell cmdlet"
	case "application":
		return "application"
	case "externalscript":
		return "external script"
	case "function":
		return "shell function"
	default:
		return value
	}
}

func discoveryCommandsForInspection(token string, inspection platform.CommandInspection) []string {
	commands := make([]string, 0, 4)
	switch inspection.Shell {
	case "powershell":
		commands = append(commands, "Get-Command "+token)
		if inspection.Kind == "alias" && inspection.Definition != "" {
			commands = append(commands, "Get-Help "+inspection.Definition+" -Detailed")
		} else {
			commands = append(commands, "Get-Help "+token+" -Detailed")
		}
		commands = append(commands, "where.exe "+token)
	default:
		commands = append(commands, "command -v "+token, "type -a "+token, "which "+token)
	}
	return commands
}

func (s *Service) discoveryCommands(token string) []string {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil
	}
	switch normalizedShellName(s.shell) {
	case "powershell":
		return []string{"Get-Command " + token, "where.exe " + token, "neoassist search " + token}
	case "cmd":
		return []string{"where " + token, "neoassist search " + token}
	default:
		return []string{"command -v " + token, "which " + token, "neoassist search " + token}
	}
}

func shouldPreferTopic(query string, score int) bool {
	return len(strings.Fields(query)) > 1 && score >= 2
}

func normalizedShellName(shell string) string {
	shell = strings.ToLower(strings.TrimSpace(shell))
	shell = strings.TrimSuffix(filepath.Base(shell), ".exe")
	if strings.HasSuffix(shell, "pwsh") || strings.Contains(shell, "powershell") {
		return "powershell"
	}
	if strings.HasSuffix(shell, "cmd") {
		return "cmd"
	}
	if strings.HasSuffix(shell, "zsh") {
		return "zsh"
	}
	if strings.HasSuffix(shell, "bash") {
		return "bash"
	}
	return shell
}

func (s *Service) fallbackInspection(token string) (platform.CommandInspection, bool) {
	shell := normalizedShellName(s.shell)
	name := strings.ToLower(strings.TrimSpace(token))
	if name == "" {
		return platform.CommandInspection{}, false
	}

	switch shell {
	case "powershell":
		switch name {
		case "pwd", "get-location":
			return platform.CommandInspection{Query: token, Name: token, Kind: "alias", Shell: shell, Definition: "Get-Location", Available: true}, true
		case "cd", "set-location":
			return platform.CommandInspection{Query: token, Name: token, Kind: "alias", Shell: shell, Definition: "Set-Location", Available: true}, true
		case "ls", "dir", "get-childitem":
			return platform.CommandInspection{Query: token, Name: token, Kind: "alias", Shell: shell, Definition: "Get-ChildItem", Available: true}, true
		case "cat", "get-content":
			return platform.CommandInspection{Query: token, Name: token, Kind: "alias", Shell: shell, Definition: "Get-Content", Available: true}, true
		case "gcm", "get-command":
			return platform.CommandInspection{Query: token, Name: token, Kind: "alias", Shell: shell, Definition: "Get-Command", Available: true}, true
		}
	case "bash", "zsh", "sh":
		switch name {
		case "pwd", "cd", "echo", "history", "source":
			return platform.CommandInspection{Query: token, Name: token, Kind: "builtin", Shell: shell, Definition: token, Available: true}, true
		case "ls", "cat", "grep", "which", "type":
			return platform.CommandInspection{Query: token, Name: token, Kind: "application", Shell: shell, Definition: token, Available: true}, true
		}
	case "cmd":
		switch name {
		case "cd", "dir", "type", "echo", "set":
			return platform.CommandInspection{Query: token, Name: token, Kind: "builtin", Shell: shell, Definition: token, Available: true}, true
		}
	}

	return platform.CommandInspection{}, false
}

func min3(left, middle, right int) int {
	if left < middle {
		if left < right {
			return left
		}
		return right
	}
	if middle < right {
		return middle
	}
	return right
}

func max(left, right int) int {
	if left > right {
		return left
	}
	return right
}

func defaultTopics() []topic {
	return []topic{
		{
			Aliases:  []string{"git merge conflict", "merge conflict", "git conflict"},
			Keywords: []string{"git", "merge", "conflict"},
			Response: Response{
				Title:   "Git merge conflict",
				Summary: "Git stopped the merge because two branches changed the same region of a file and it cannot decide which version to keep.",
				KeyPoints: []string{
					"Run `git status` first to see every conflicted file before editing anything.",
					"Open each conflicted file and resolve the conflict markers by choosing or combining the right content.",
					"After fixing a file, stage it with `git add <file>` and complete the merge with `git commit`.",
				},
				SuggestedCommands: []string{
					"git status",
					"git diff --name-only --diff-filter=U",
					"git add <resolved-file>",
					"git commit",
				},
				RelatedTopics: []string{"git rebase conflict", "git stash", "git restore"},
			},
		},
		{
			Aliases:  []string{"permission denied", "eacces", "access denied"},
			Keywords: []string{"permission", "denied", "access", "eacces"},
			Response: Response{
				Title:   "Permission denied",
				Summary: "The current user or process tried to access a file, socket, or command without the required permissions.",
				KeyPoints: []string{
					"Confirm which path or executable triggered the error because permission issues are often path-specific.",
					"Check file ownership, execute bits, and whether the target path requires administrator or root privileges.",
					"Avoid using elevated privileges as a first fix when the real issue is incorrect ownership or a bad install path.",
				},
				SuggestedCommands: []string{
					"ls -la <path>",
					"chmod +x <file>",
					"icacls <path>",
					"Get-Acl <path>",
				},
				RelatedTopics: []string{"command not found", "file not found"},
			},
		},
		{
			Aliases:  []string{"command not found", "not recognized as an internal or external command"},
			Keywords: []string{"command", "not", "found", "recognized", "path"},
			Response: Response{
				Title:   "Command is missing or not on PATH",
				Summary: "The shell cannot find the executable you asked it to run, either because it is not installed or the PATH variable does not include its location.",
				KeyPoints: []string{
					"First confirm the command name is spelled correctly and matches the package you installed.",
					"Check whether the executable exists on disk and whether its install folder is present in PATH.",
					"On Windows, a new terminal session is often required after changing PATH or installing a tool.",
				},
				SuggestedCommands: []string{
					"where <command>",
					"Get-Command <command>",
					"which <command>",
					"echo $PATH",
				},
				RelatedTopics: []string{"permission denied", "shell profile"},
			},
		},
		{
			Aliases:  []string{"docker daemon", "cannot connect to the docker daemon", "docker engine not running"},
			Keywords: []string{"docker", "daemon", "engine", "connect"},
			Response: Response{
				Title:   "Docker daemon is unavailable",
				Summary: "The Docker CLI is installed, but the background engine that actually runs containers is not reachable.",
				KeyPoints: []string{
					"Make sure Docker Desktop or the Docker service is running before retrying the command.",
					"On Linux, verify the daemon status and whether the user belongs to the `docker` group.",
					"On Windows, WSL integration and virtualization settings can also block Docker from starting correctly.",
				},
				SuggestedCommands: []string{
					"docker info",
					"docker context ls",
					"systemctl status docker",
					"Get-Service com.docker.service",
				},
				RelatedTopics: []string{"docker compose up", "port already in use"},
			},
		},
		{
			Aliases:  []string{"port already in use", "address already in use", "port conflict"},
			Keywords: []string{"address", "already", "in", "use", "port"},
			Response: Response{
				Title:   "A local port is already occupied",
				Summary: "The application tried to bind to a port that another process is already using.",
				KeyPoints: []string{
					"Identify the process that owns the port before deciding whether to stop it or change your app configuration.",
					"This commonly happens after a previous dev server crashed and left the port occupied.",
					"Changing the port is safer for shared environments where another service intentionally owns the default port.",
				},
				SuggestedCommands: []string{
					"lsof -i :3000",
					"netstat -ano | findstr :3000",
					"kill -9 <pid>",
					"taskkill /PID <pid> /F",
				},
				RelatedTopics: []string{"docker compose", "connection refused"},
			},
		},
		{
			Aliases:  []string{"python virtual environment", "python venv", "activate venv"},
			Keywords: []string{"python", "venv", "virtualenv", "activate"},
			Response: Response{
				Title:   "Python virtual environment workflow",
				Summary: "Virtual environments isolate Python packages per project so global package installs do not collide across repositories.",
				KeyPoints: []string{
					"Create a local environment with `python -m venv .venv` and keep it inside the project directory.",
					"Activate it before installing packages so `pip` writes dependencies into the project-scoped environment.",
					"Commit `requirements.txt` or a lockfile, not the `.venv` directory itself.",
				},
				SuggestedCommands: []string{
					"python -m venv .venv",
					".venv\\Scripts\\Activate.ps1",
					"source .venv/bin/activate",
					"pip install -r requirements.txt",
				},
				RelatedTopics: []string{"module not found", "pip install"},
			},
		},
		{
			Aliases:  []string{"kubectl logs", "kubernetes logs"},
			Keywords: []string{"kubectl", "logs", "pod", "kubernetes"},
			Response: Response{
				Title:   "Inspecting Kubernetes pod logs",
				Summary: "Use `kubectl logs` when you need the stdout or stderr stream from a container running in a cluster.",
				KeyPoints: []string{
					"Identify the namespace and exact pod name first because log lookups are namespace-scoped.",
					"Multi-container pods require the `-c <container>` flag to select the right container.",
					"Use `-f` for live tailing and `--previous` when a container restarted and you need the prior crash logs.",
				},
				SuggestedCommands: []string{
					"kubectl get pods -A",
					"kubectl logs <pod> -n <namespace>",
					"kubectl logs <pod> -c <container> -f",
					"kubectl describe pod <pod> -n <namespace>",
				},
				RelatedTopics: []string{"connection refused", "container crash"},
			},
		},
		{
			Aliases:  []string{"npm install failed", "module not found", "cannot find module"},
			Keywords: []string{"npm", "module", "node", "package", "install"},
			Response: Response{
				Title:   "Node package resolution issue",
				Summary: "Node could not find a dependency on disk or the install state is inconsistent with the lockfile and project configuration.",
				KeyPoints: []string{
					"Start by checking whether the missing package is listed in `package.json` and whether the lockfile is in sync.",
					"Deleting `node_modules` and reinstalling is useful only after confirming the dependency graph itself is correct.",
					"Workspace or monorepo setups often fail because the command is run from the wrong package directory.",
				},
				SuggestedCommands: []string{
					"npm install",
					"npm ci",
					"npm ls <package>",
					"node -p \"process.cwd()\"",
				},
				RelatedTopics: []string{"command not found", "permission denied"},
			},
		},
	}
}

func defaultCommandDocs() []commandDoc {
	return []commandDoc{
		{
			Name:    "git",
			Aliases: []string{"git"},
			Summary: "Git tracks changes, branches, and collaboration workflows for source code repositories.",
			OperationalTips: []string{
				"Use `git status` before risky operations so you know whether you are carrying local changes.",
				"Prefer inspecting history with `git log --oneline --graph --decorate` when you need branch context.",
				"Keep `git diff` and `git restore` close at hand when reviewing local edits.",
			},
			Examples:      []string{"git status", "git switch -c feature/neoassist", "git log --oneline --graph --decorate -15"},
			RelatedTopics: []string{"git merge conflict", "git stash", "git restore"},
		},
		{
			Name:    "docker",
			Aliases: []string{"docker"},
			Summary: "Docker packages applications into portable container images and runs them against the local engine or a remote context.",
			OperationalTips: []string{
				"Check `docker ps` and `docker logs` first when a container starts but does not behave as expected.",
				"`docker compose up -d` is for multi-service local environments and keeps services running in the background.",
				"Confirm bind mounts and environment files because local path mistakes are a common source of broken containers.",
			},
			Examples:      []string{"docker ps", "docker logs <container>", "docker compose up -d"},
			RelatedTopics: []string{"docker daemon", "port already in use", "docker compose up"},
		},
		{
			Name:    "go",
			Aliases: []string{"go"},
			Summary: "Go includes a built-in toolchain for compiling, testing, formatting, and dependency management.",
			OperationalTips: []string{
				"`go test ./...` is the default project-wide validation command for most Go repositories.",
				"Run `gofmt -w` on changed files before commits to keep formatting deterministic.",
				"`go mod tidy` removes stale dependencies and adds missing ones discovered from imports.",
			},
			Examples:      []string{"go test ./...", "go build ./cmd/neoassist", "go mod tidy"},
			RelatedTopics: []string{"module not found", "go panic"},
		},
		{
			Name:    "kubectl",
			Aliases: []string{"kubectl"},
			Summary: "kubectl is the control-plane CLI for inspecting and changing Kubernetes resources.",
			OperationalTips: []string{
				"Always confirm your active cluster and namespace before editing or deleting resources.",
				"`kubectl describe` is often more informative than raw YAML when debugging live workloads.",
				"Use labels and selectors to work with deployment groups instead of copying pod names manually.",
			},
			Examples:      []string{"kubectl config get-contexts", "kubectl get pods -A", "kubectl describe deployment api -n staging"},
			RelatedTopics: []string{"kubectl logs", "connection refused"},
		},
		{
			Name:    "PowerShell",
			Aliases: []string{"powershell", "pwsh"},
			Summary: "PowerShell is the object-oriented shell on Windows and is also available cross-platform as `pwsh`.",
			OperationalTips: []string{
				"Use `Get-Command` to discover executables, functions, and aliases available in the current session.",
				"Pipelines pass structured objects instead of plain text when both commands are native PowerShell cmdlets.",
				"Execution policy and profile scripts can affect startup behavior between machines.",
			},
			Examples:      []string{"Get-ChildItem -Force", "Get-Command git", "$env:Path -split ';'"},
			RelatedTopics: []string{"shell profile", "command not found"},
		},
		{
			Name:    "Get-Location",
			Aliases: []string{"pwd", "get-location"},
			Summary: "`pwd` prints the current working directory. In PowerShell it resolves to the `Get-Location` command.",
			OperationalTips: []string{
				"Use it before relative-path commands so you know exactly which directory the shell is operating in.",
				"Pair it with `Set-Location` or `Resolve-Path` when debugging path-related failures.",
			},
			Examples:      []string{"pwd", "Get-Location", "Resolve-Path ."},
			RelatedTopics: []string{"cd", "file not found", "command not found"},
		},
		{
			Name:    "Set-Location",
			Aliases: []string{"cd", "set-location"},
			Summary: "`cd` changes the current working directory for the active shell session.",
			OperationalTips: []string{
				"Use absolute paths when scripting so you do not depend on a caller's current directory.",
				"Check the target path first when a build or deploy step starts failing after a directory change.",
			},
			Examples:      []string{"cd ..", "Set-Location C:\\Projects", "pwd"},
			RelatedTopics: []string{"pwd", "missing file or directory"},
		},
		{
			Name:    "Get-ChildItem",
			Aliases: []string{"ls", "dir", "get-childitem"},
			Summary: "`ls` lists files and directories. In PowerShell it commonly resolves to `Get-ChildItem`.",
			OperationalTips: []string{
				"Use `-Force` when you need to include hidden files and directories in the listing.",
				"Filter early with `-Filter` or by passing a path to keep large listings readable.",
			},
			Examples:      []string{"ls", "Get-ChildItem -Force", "Get-ChildItem .\\logs -Filter *.txt"},
			RelatedTopics: []string{"pwd", "missing file or directory"},
		},
		{
			Name:    "Get-Command",
			Aliases: []string{"get-command", "gcm", "which", "where"},
			Summary: "`Get-Command` shows how the current shell resolves a command name, including aliases, cmdlets, functions, and executables.",
			OperationalTips: []string{
				"Use it first when a command behaves differently across machines or shells.",
				"Pair it with `Select-Object *` when you need the full metadata for a command resolution result.",
			},
			Examples:      []string{"Get-Command pwd", "Get-Command git | Select-Object *", "where.exe git"},
			RelatedTopics: []string{"command not found", "shell profile"},
		},
		{
			Name:    "ffmpeg",
			Aliases: []string{"ffmpeg"},
			Summary: "ffmpeg is a media-processing CLI used for transcoding, trimming, remuxing, and inspecting audio or video files.",
			OperationalTips: []string{
				"Start with `-hide_banner -i <file>` to inspect the input streams before writing conversion commands.",
				"Be explicit about codecs and output containers when reproducibility matters across machines.",
				"Use `ffprobe` for metadata and stream inspection when you do not need to write a new output file.",
			},
			Examples: []string{
				"ffmpeg -hide_banner -i input.mp4 output.webm",
				"ffmpeg -i input.mov -c:v libx264 -c:a aac output.mp4",
				"ffmpeg -i input.mp4 -vn -c:a libmp3lame output.mp3",
			},
			RelatedTopics: []string{"command not found", "file not found"},
		},
		{
			Name:    "python",
			Aliases: []string{"python", "python3"},
			Summary: "Python runs scripts, project tools, and module entrypoints from the current interpreter environment.",
			OperationalTips: []string{
				"Confirm which interpreter you are using before installing packages or running project scripts.",
				"Prefer `python -m <module>` when invoking tools installed into the current virtual environment.",
			},
			Examples:      []string{"python --version", "python -m venv .venv", "python -m pip install -r requirements.txt"},
			RelatedTopics: []string{"python virtual environment", "module not found"},
		},
		{
			Name:    "npm",
			Aliases: []string{"npm"},
			Summary: "npm installs Node dependencies, runs package scripts, and manages lockfile-based project state.",
			OperationalTips: []string{
				"Use `npm ci` for clean reproducible installs in CI or when the lockfile should be authoritative.",
				"Check `package.json` scripts before inventing manual commands that already exist in the project.",
			},
			Examples:      []string{"npm install", "npm ci", "npm run build"},
			RelatedTopics: []string{"module not found", "permission denied"},
		},
	}
}

func indexCommandDocs(docs []commandDoc) map[string]commandDoc {
	index := make(map[string]commandDoc)
	for _, doc := range docs {
		for _, alias := range doc.Aliases {
			index[strings.ToLower(strings.TrimSpace(alias))] = doc
		}
	}
	return index
}

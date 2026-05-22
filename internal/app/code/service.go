package code

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

var diffHunkPattern = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,\d+)? @@`)

type FileStat struct {
	Path       string    `json:"path"`
	Extension  string    `json:"extension"`
	Size       int64     `json:"size"`
	ModifiedAt time.Time `json:"modified_at"`
}

type ExtensionStat struct {
	Extension string `json:"extension"`
	Count     int    `json:"count"`
	Bytes     int64  `json:"bytes"`
}

type RepoMap struct {
	Root        string          `json:"root"`
	TotalFiles  int             `json:"total_files"`
	TotalBytes  int64           `json:"total_bytes"`
	ByExtension []ExtensionStat `json:"by_extension"`
	Files       []FileStat      `json:"files"`
}

type SearchMatch struct {
	Path    string `json:"path"`
	Line    int    `json:"line"`
	Snippet string `json:"snippet"`
}

type FileLine struct {
	Number int    `json:"number"`
	Text   string `json:"text"`
}

type FileExcerpt struct {
	Path       string     `json:"path"`
	StartLine  int        `json:"start_line"`
	EndLine    int        `json:"end_line"`
	TotalLines int        `json:"total_lines"`
	Lines      []FileLine `json:"lines"`
}

type FileSuggestion struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
	Risk   string `json:"risk"`
}

type DiffResult struct {
	Root      string   `json:"root"`
	Path      string   `json:"path"`
	Cached    bool     `json:"cached"`
	Unified   int      `json:"unified"`
	Files     []string `json:"files"`
	Text      string   `json:"text"`
	Truncated bool     `json:"truncated"`
}

type PatchResult struct {
	Root      string   `json:"root"`
	Files     []string `json:"files"`
	CheckOnly bool     `json:"check_only"`
	Cached    bool     `json:"cached"`
	OK        bool     `json:"ok"`
	Applied   bool     `json:"applied"`
	Output    string   `json:"output"`
}

type ReviewFile struct {
	Path      string `json:"path"`
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
	Hunks     int    `json:"hunks"`
	Risk      string `json:"risk"`
}

type ReviewFinding struct {
	Severity string `json:"severity"`
	Path     string `json:"path,omitempty"`
	Line     int    `json:"line,omitempty"`
	Title    string `json:"title"`
	Detail   string `json:"detail"`
}

type ReviewResult struct {
	Root     string          `json:"root"`
	Path     string          `json:"path"`
	Cached   bool            `json:"cached"`
	Summary  string          `json:"summary"`
	Empty    bool            `json:"empty"`
	Files    []ReviewFile    `json:"files"`
	Findings []ReviewFinding `json:"findings"`
	Commands []string        `json:"commands"`
}

type DraftPlan struct {
	Goal     string           `json:"goal"`
	Summary  string           `json:"summary"`
	Files    []FileSuggestion `json:"files"`
	Commands []string         `json:"commands"`
	Risks    []string         `json:"risks"`
	Matches  []SearchMatch    `json:"matches,omitempty"`
	UsedAI   bool             `json:"used_ai"`
}

type AIPlanner interface {
	PlanCodeChange(ctx context.Context, input PlanInput) (DraftPlan, error)
}

type PlanInput struct {
	Goal          string
	WorkspaceRoot string
	RepoMap       RepoMap
	Matches       []SearchMatch
	Files         []FileStat
}

type Service struct {
	root string
	ai   AIPlanner
}

func NewService(root string, ai AIPlanner) *Service {
	root = strings.TrimSpace(root)
	if root == "" || root == "." {
		root = ""
	} else if abs, err := filepath.Abs(root); err == nil {
		root = abs
	}
	return &Service{root: root, ai: ai}
}

func (s *Service) Root() string {
	return s.root
}

func (s *Service) Map(ctx context.Context, limit int) (RepoMap, error) {
	root, err := s.resolveRoot()
	if err != nil {
		return RepoMap{}, err
	}
	if limit <= 0 {
		limit = 80
	}

	files := make([]FileStat, 0, limit)
	byExtension := make(map[string]*ExtensionStat)
	var totalBytes int64
	var totalFiles int

	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if shouldSkipPath(rel, d) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if !isCodeFile(path) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		totalFiles++
		totalBytes += info.Size()
		stat := FileStat{
			Path:       filepath.ToSlash(rel),
			Extension:  strings.ToLower(filepath.Ext(path)),
			Size:       info.Size(),
			ModifiedAt: info.ModTime().UTC(),
		}
		if len(files) < limit {
			files = append(files, stat)
		}
		if ext := stat.Extension; ext != "" {
			item := byExtension[ext]
			if item == nil {
				item = &ExtensionStat{Extension: ext}
				byExtension[ext] = item
			}
			item.Count++
			item.Bytes += stat.Size
		}
		return nil
	})
	if err != nil {
		return RepoMap{}, fmt.Errorf("scan workspace: %w", err)
	}

	sort.Slice(files, func(i, j int) bool {
		if files[i].Size == files[j].Size {
			return files[i].Path < files[j].Path
		}
		return files[i].Size > files[j].Size
	})
	if len(files) > limit {
		files = files[:limit]
	}

	extensions := make([]ExtensionStat, 0, len(byExtension))
	for _, item := range byExtension {
		extensions = append(extensions, *item)
	}
	sort.Slice(extensions, func(i, j int) bool {
		if extensions[i].Count == extensions[j].Count {
			return extensions[i].Extension < extensions[j].Extension
		}
		return extensions[i].Count > extensions[j].Count
	})

	return RepoMap{
		Root:        root,
		TotalFiles:  totalFiles,
		TotalBytes:  totalBytes,
		ByExtension: extensions,
		Files:       files,
	}, nil
}

func (s *Service) Show(ctx context.Context, relative string, startLine, maxLines int) (FileExcerpt, error) {
	root, err := s.resolveRoot()
	if err != nil {
		return FileExcerpt{}, err
	}
	if startLine <= 0 {
		startLine = 1
	}
	if maxLines <= 0 {
		maxLines = 120
	}
	path, err := s.resolvePath(root, relative)
	if err != nil {
		return FileExcerpt{}, err
	}
	file, err := os.Open(path)
	if err != nil {
		return FileExcerpt{}, fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	totalLines := 0
	excerpt := FileExcerpt{
		Path:      filepath.ToSlash(relative),
		StartLine: startLine,
		EndLine:   startLine - 1,
		Lines:     make([]FileLine, 0, maxLines),
	}
	for scanner.Scan() {
		totalLines++
		if totalLines < startLine {
			continue
		}
		if totalLines >= startLine+maxLines {
			continue
		}
		excerpt.Lines = append(excerpt.Lines, FileLine{
			Number: totalLines,
			Text:   scanner.Text(),
		})
	}
	if err := scanner.Err(); err != nil {
		return FileExcerpt{}, fmt.Errorf("read file: %w", err)
	}
	if totalLines < startLine {
		return FileExcerpt{}, fmt.Errorf("start line %d is beyond the end of file", startLine)
	}
	excerpt.TotalLines = totalLines
	excerpt.EndLine = startLine + len(excerpt.Lines) - 1
	return excerpt, nil
}

func (s *Service) Search(ctx context.Context, query string, limit int) ([]SearchMatch, error) {
	root, err := s.resolveRoot()
	if err != nil {
		return nil, err
	}
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, errors.New("search query is required")
	}
	if limit <= 0 {
		limit = 20
	}

	needle := strings.ToLower(query)
	matches := make([]SearchMatch, 0, limit)
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if shouldSkipPath(rel, d) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() || !isCodeFile(path) {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return nil
		}

		scanner := bufio.NewScanner(file)
		lineNumber := 0
		for scanner.Scan() {
			lineNumber++
			line := scanner.Text()
			if strings.Contains(strings.ToLower(line), needle) {
				matches = append(matches, SearchMatch{
					Path:    filepath.ToSlash(rel),
					Line:    lineNumber,
					Snippet: trimLine(line),
				})
				if len(matches) >= limit {
					_ = file.Close()
					return fs.SkipAll
				}
			}
		}
		if err := scanner.Err(); err != nil {
			_ = file.Close()
			return err
		}
		return file.Close()
	})
	if err != nil && !errors.Is(err, fs.SkipAll) {
		return nil, fmt.Errorf("search workspace: %w", err)
	}
	return matches, nil
}

func (s *Service) Draft(ctx context.Context, goal string, useAI bool) (DraftPlan, error) {
	mapData, err := s.Map(ctx, 120)
	if err != nil {
		return DraftPlan{}, err
	}
	matches, err := s.Search(ctx, goal, 12)
	if err != nil {
		return DraftPlan{}, err
	}

	plan := localDraft(goal, mapData, matches)
	if useAI && s.ai != nil {
		aiPlan, err := s.ai.PlanCodeChange(ctx, PlanInput{
			Goal:          goal,
			WorkspaceRoot: mapData.Root,
			RepoMap:       mapData,
			Matches:       matches,
			Files:         mapData.Files,
		})
		if err == nil {
			if aiPlan.Summary != "" {
				plan.Summary = aiPlan.Summary
			}
			if len(aiPlan.Files) > 0 {
				plan.Files = mergeSuggestions(plan.Files, aiPlan.Files)
			}
			if len(aiPlan.Commands) > 0 {
				plan.Commands = dedupeStrings(append(plan.Commands, aiPlan.Commands...))
			}
			if len(aiPlan.Risks) > 0 {
				plan.Risks = dedupeStrings(append(plan.Risks, aiPlan.Risks...))
			}
			plan.UsedAI = true
		}
	}
	return plan, nil
}

func (s *Service) Diff(ctx context.Context, relative string, cached bool, unified int) (DiffResult, error) {
	root, err := s.resolveRoot()
	if err != nil {
		return DiffResult{}, err
	}
	if unified <= 0 {
		unified = 3
	}

	args := []string{"-C", root, "diff", fmt.Sprintf("--unified=%d", unified)}
	if cached {
		args = append(args, "--cached")
	}
	if strings.TrimSpace(relative) != "" {
		path, err := s.resolvePath(root, relative)
		if err != nil {
			return DiffResult{}, err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return DiffResult{}, fmt.Errorf("resolve diff path: %w", err)
		}
		args = append(args, "--", filepath.ToSlash(rel))
	}

	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = root
	output, err := cmd.CombinedOutput()
	if err != nil {
		if len(output) > 0 {
			return DiffResult{}, fmt.Errorf("git diff: %w: %s", err, strings.TrimSpace(string(output)))
		}
		return DiffResult{}, fmt.Errorf("git diff: %w", err)
	}

	text := string(output)
	files := parseDiffFiles(text)
	truncated := false
	if len(text) > 120000 {
		text = text[:120000]
		truncated = true
	}
	return DiffResult{
		Root:      root,
		Path:      filepath.ToSlash(strings.TrimSpace(relative)),
		Cached:    cached,
		Unified:   unified,
		Files:     files,
		Text:      text,
		Truncated: truncated,
	}, nil
}

func (s *Service) CheckPatch(ctx context.Context, patch string, cached bool) (PatchResult, error) {
	return s.applyPatch(ctx, patch, cached, true)
}

func (s *Service) ApplyPatch(ctx context.Context, patch string, cached bool) (PatchResult, error) {
	return s.applyPatch(ctx, patch, cached, false)
}

func (s *Service) Review(ctx context.Context, relative string, cached bool) (ReviewResult, error) {
	diff, err := s.Diff(ctx, relative, cached, 3)
	if err != nil {
		return ReviewResult{}, err
	}
	result := reviewDiff(diff)
	return result, nil
}

func (s *Service) applyPatch(ctx context.Context, patch string, cached bool, checkOnly bool) (PatchResult, error) {
	root, err := s.resolveRoot()
	if err != nil {
		return PatchResult{}, err
	}
	if strings.TrimSpace(patch) == "" {
		return PatchResult{}, errors.New("patch contents are required")
	}
	files, err := validatePatchPaths(root, patch)
	if err != nil {
		return PatchResult{}, err
	}

	args := []string{"-C", root, "apply"}
	if cached {
		args = append(args, "--cached")
	}
	if checkOnly {
		args = append(args, "--check")
	}
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = root
	cmd.Stdin = strings.NewReader(patch)
	output, err := cmd.CombinedOutput()
	result := PatchResult{
		Root:      root,
		Files:     files,
		CheckOnly: checkOnly,
		Cached:    cached,
		OK:        err == nil,
		Applied:   !checkOnly && err == nil,
		Output:    strings.TrimSpace(string(output)),
	}
	if err != nil {
		if result.Output != "" {
			return result, fmt.Errorf("git apply: %w: %s", err, result.Output)
		}
		return result, fmt.Errorf("git apply: %w", err)
	}
	return result, nil
}

func reviewDiff(diff DiffResult) ReviewResult {
	result := ReviewResult{
		Root:    diff.Root,
		Path:    diff.Path,
		Cached:  diff.Cached,
		Summary: "No workspace changes were found.",
		Empty:   strings.TrimSpace(diff.Text) == "",
	}
	if result.Empty {
		return result
	}
	result.Files, result.Findings = parseReviewDiff(diff.Text)
	if diff.Truncated {
		result.Findings = append(result.Findings, ReviewFinding{
			Severity: "high",
			Title:    "Diff output was truncated",
			Detail:   "Review the full Git diff before applying or committing this change.",
		})
	}
	result.Findings = append(result.Findings, reviewFileFindings(result.Files)...)
	result.Files = applyFindingRisk(result.Files, result.Findings)
	result.Commands = reviewCommands(result.Files)
	result.Summary = reviewSummary(result.Files, result.Findings)
	return result
}

func parseReviewDiff(text string) ([]ReviewFile, []ReviewFinding) {
	stats := make(map[string]*ReviewFile)
	order := make([]string, 0)
	findings := make([]ReviewFinding, 0)
	currentPath := ""
	newLine := 0

	ensure := func(path string) *ReviewFile {
		path = filepath.ToSlash(strings.TrimSpace(path))
		if path == "" {
			return nil
		}
		item := stats[path]
		if item == nil {
			item = &ReviewFile{Path: path, Risk: "low"}
			stats[path] = item
			order = append(order, path)
		}
		return item
	}

	for _, line := range strings.Split(text, "\n") {
		switch {
		case strings.HasPrefix(line, "diff --git "):
			parts := strings.Fields(line)
			if len(parts) >= 4 {
				currentPath = strings.TrimPrefix(parts[2], "a/")
				ensure(currentPath)
			}
		case strings.HasPrefix(line, "+++ "):
			fields := strings.Fields(line)
			if len(fields) >= 2 && fields[1] != "/dev/null" {
				currentPath = trimPatchPrefix(fields[1])
				ensure(currentPath)
			}
		case strings.HasPrefix(line, "@@ "):
			match := diffHunkPattern.FindStringSubmatch(line)
			if len(match) == 2 {
				_, _ = fmt.Sscanf(match[1], "%d", &newLine)
			}
			if file := ensure(currentPath); file != nil {
				file.Hunks++
			}
		case strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++"):
			if file := ensure(currentPath); file != nil {
				file.Additions++
			}
			findings = append(findings, reviewAddedLine(currentPath, newLine, line[1:])...)
			newLine++
		case strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "---"):
			if file := ensure(currentPath); file != nil {
				file.Deletions++
			}
		default:
			if strings.HasPrefix(line, " ") || line == "" {
				newLine++
			}
		}
	}

	files := make([]ReviewFile, 0, len(order))
	for _, path := range order {
		item := stats[path]
		item.Risk = reviewFileRisk(*item)
		files = append(files, *item)
	}
	return files, findings
}

func reviewAddedLine(path string, lineNumber int, value string) []ReviewFinding {
	lower := strings.ToLower(value)
	findings := make([]ReviewFinding, 0)
	if looksLikeSecretAddition(lower) {
		findings = append(findings, ReviewFinding{
			Severity: "high",
			Path:     filepath.ToSlash(path),
			Line:     lineNumber,
			Title:    "Potential secret added",
			Detail:   "The added line contains credential-like text. Move secrets to environment variables or a secret store.",
		})
	}
	if strings.Contains(value, "panic(") {
		findings = append(findings, ReviewFinding{
			Severity: "medium",
			Path:     filepath.ToSlash(path),
			Line:     lineNumber,
			Title:    "New panic path",
			Detail:   "A new panic can crash the CLI. Prefer returning contextual errors unless the state is unrecoverable.",
		})
	}
	if strings.Contains(value, "fmt.Println") || strings.Contains(value, "console.log") {
		findings = append(findings, ReviewFinding{
			Severity: "low",
			Path:     filepath.ToSlash(path),
			Line:     lineNumber,
			Title:    "Debug-style output added",
			Detail:   "Confirm this output belongs in the user-facing command path.",
		})
	}
	return findings
}

func reviewFileFindings(files []ReviewFile) []ReviewFinding {
	findings := make([]ReviewFinding, 0)
	for _, file := range files {
		changed := file.Additions + file.Deletions
		ext := strings.ToLower(filepath.Ext(file.Path))
		base := strings.ToLower(filepath.Base(file.Path))
		switch {
		case base == "go.mod" || base == "go.sum":
			findings = append(findings, ReviewFinding{
				Severity: "medium",
				Path:     file.Path,
				Title:    "Dependency metadata changed",
				Detail:   "Dependency changes should be checked with `go mod tidy` and the full test suite.",
			})
		case ext == ".json" || ext == ".yaml" || ext == ".yml" || ext == ".toml":
			findings = append(findings, ReviewFinding{
				Severity: "medium",
				Path:     file.Path,
				Title:    "Configuration file changed",
				Detail:   "Validate config migration and default behavior for existing users.",
			})
		case ext == ".ps1" || ext == ".sh":
			findings = append(findings, ReviewFinding{
				Severity: "medium",
				Path:     file.Path,
				Title:    "Shell script changed",
				Detail:   "Review quoting, path handling, and cross-platform assumptions before running this script.",
			})
		}
		if changed >= 300 {
			findings = append(findings, ReviewFinding{
				Severity: "medium",
				Path:     file.Path,
				Title:    "Large file change",
				Detail:   fmt.Sprintf("%d lines changed in one file. Consider splitting review by behavior or module.", changed),
			})
		}
	}
	return findings
}

func reviewFileRisk(file ReviewFile) string {
	changed := file.Additions + file.Deletions
	ext := strings.ToLower(filepath.Ext(file.Path))
	base := strings.ToLower(filepath.Base(file.Path))
	switch {
	case changed >= 300:
		return "medium"
	case base == "go.mod" || base == "go.sum":
		return "medium"
	case ext == ".json" || ext == ".yaml" || ext == ".yml" || ext == ".toml" || ext == ".ps1" || ext == ".sh":
		return "medium"
	default:
		return "low"
	}
}

func applyFindingRisk(files []ReviewFile, findings []ReviewFinding) []ReviewFile {
	risks := make(map[string]string)
	for _, finding := range findings {
		if finding.Path == "" {
			continue
		}
		current := risks[finding.Path]
		switch {
		case finding.Severity == "high":
			risks[finding.Path] = "high"
		case finding.Severity == "medium" && current != "high":
			risks[finding.Path] = "medium"
		}
	}
	for index := range files {
		if risk := risks[files[index].Path]; risk != "" {
			files[index].Risk = risk
		}
	}
	return files
}

func reviewCommands(files []ReviewFile) []string {
	commands := []string{}
	hasGo := false
	hasGoMod := false
	hasDocs := false
	for _, file := range files {
		ext := strings.ToLower(filepath.Ext(file.Path))
		base := strings.ToLower(filepath.Base(file.Path))
		if ext == ".go" {
			hasGo = true
		}
		if base == "go.mod" || base == "go.sum" {
			hasGoMod = true
		}
		if ext == ".md" {
			hasDocs = true
		}
	}
	if hasGoMod {
		commands = append(commands, "go mod tidy")
	}
	if hasGo {
		commands = append(commands, "gofmt -w <changed-go-files>")
		commands = append(commands, "go test ./...")
	}
	if hasDocs && !hasGo {
		commands = append(commands, "neoassist code diff")
	}
	if len(commands) == 0 {
		commands = append(commands, "neoassist code diff")
	}
	return dedupeStrings(commands)
}

func reviewSummary(files []ReviewFile, findings []ReviewFinding) string {
	additions := 0
	deletions := 0
	for _, file := range files {
		additions += file.Additions
		deletions += file.Deletions
	}
	high := 0
	medium := 0
	for _, finding := range findings {
		switch finding.Severity {
		case "high":
			high++
		case "medium":
			medium++
		}
	}
	return fmt.Sprintf("Reviewed %d changed file(s), +%d/-%d lines, %d high and %d medium finding(s).", len(files), additions, deletions, high, medium)
}

func containsAny(value string, needles []string) bool {
	for _, needle := range needles {
		if strings.Contains(value, needle) {
			return true
		}
	}
	return false
}

func looksLikeSecretAddition(value string) bool {
	if !containsAny(value, []string{"password", "passwd", "api_key", "apikey", "secret", "token", "private_key"}) {
		return false
	}
	return strings.Contains(value, "=") || strings.Contains(value, ":") || strings.Contains(value, ":=")
}

func localDraft(goal string, mapData RepoMap, matches []SearchMatch) DraftPlan {
	files := pickCandidateFiles(goal, mapData.Files, matches)
	commands := suggestedCommands(goal)
	risks := []string{}
	if len(files) == 0 {
		risks = append(risks, "No direct file matches were found; inspect the repo map before editing.")
	}
	if len(matches) == 0 {
		risks = append(risks, "No content matches were found; the goal may need broader search terms.")
	}
	summary := "Drafted a workspace-aware change plan from file names and content matches."
	if len(files) > 0 {
		summary = "Drafted a focused change plan around the most relevant files."
	}
	return DraftPlan{
		Goal:     goal,
		Summary:  summary,
		Files:    files,
		Commands: commands,
		Risks:    risks,
		Matches:  matches,
	}
}

func pickCandidateFiles(goal string, files []FileStat, matches []SearchMatch) []FileSuggestion {
	scores := make(map[string]int)
	reasons := make(map[string][]string)
	tokens := tokenize(goal)
	for _, file := range files {
		lower := strings.ToLower(file.Path)
		score := 0
		for _, token := range tokens {
			if token == "" {
				continue
			}
			if strings.Contains(lower, token) {
				score += 4
				reasons[file.Path] = append(reasons[file.Path], "file name matches "+token)
			}
		}
		if file.Extension == ".go" {
			score++
		}
		if score > 0 {
			scores[file.Path] = score
		}
	}
	for _, match := range matches {
		scores[match.Path] += 6
		reasons[match.Path] = append(reasons[match.Path], fmt.Sprintf("content match on line %d", match.Line))
	}

	type candidate struct {
		path   string
		score  int
		reason []string
	}
	items := make([]candidate, 0, len(scores))
	for path, score := range scores {
		items = append(items, candidate{path: path, score: score, reason: reasons[path]})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].score == items[j].score {
			return items[i].path < items[j].path
		}
		return items[i].score > items[j].score
	})
	if len(items) > 5 {
		items = items[:5]
	}

	out := make([]FileSuggestion, 0, len(items))
	for _, item := range items {
		out = append(out, FileSuggestion{
			Path:   item.path,
			Reason: strings.Join(dedupeStrings(item.reason), "; "),
			Risk:   fileRisk(item.path),
		})
	}
	return out
}

func mergeSuggestions(base, extra []FileSuggestion) []FileSuggestion {
	merged := make([]FileSuggestion, 0, len(base)+len(extra))
	seen := make(map[string]struct{})
	appendItem := func(item FileSuggestion) {
		item.Path = strings.TrimSpace(item.Path)
		item.Reason = strings.TrimSpace(item.Reason)
		item.Risk = strings.ToLower(strings.TrimSpace(item.Risk))
		if item.Path == "" {
			return
		}
		key := strings.ToLower(item.Path)
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		if item.Risk == "" {
			item.Risk = fileRisk(item.Path)
		}
		merged = append(merged, item)
	}
	for _, item := range base {
		appendItem(item)
	}
	for _, item := range extra {
		appendItem(item)
	}
	if len(merged) > 5 {
		merged = merged[:5]
	}
	return merged
}

func parseDiffFiles(text string) []string {
	lines := strings.Split(text, "\n")
	files := make([]string, 0, 8)
	seen := make(map[string]struct{})
	for _, line := range lines {
		if !strings.HasPrefix(line, "diff --git ") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 4 {
			continue
		}
		path := strings.TrimPrefix(parts[2], "a/")
		if path == "" {
			continue
		}
		key := strings.ToLower(path)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		files = append(files, path)
	}
	return files
}

func validatePatchPaths(root, patch string) ([]string, error) {
	paths := make([]string, 0)
	seen := make(map[string]struct{})
	for _, line := range strings.Split(patch, "\n") {
		for _, path := range patchPathsFromLine(line) {
			if strings.TrimSpace(path) == "" {
				continue
			}
			if err := validateRelativePatchPath(root, path); err != nil {
				return nil, err
			}
			key := strings.ToLower(filepath.ToSlash(path))
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			paths = append(paths, filepath.ToSlash(path))
		}
	}
	if len(paths) == 0 {
		return nil, errors.New("patch does not contain any file paths")
	}
	return paths, nil
}

func patchPathsFromLine(line string) []string {
	line = strings.TrimSpace(line)
	if strings.HasPrefix(line, "diff --git ") {
		parts := strings.Fields(line)
		if len(parts) >= 4 {
			return []string{trimPatchPrefix(parts[2]), trimPatchPrefix(parts[3])}
		}
	}
	if strings.HasPrefix(line, "+++ ") || strings.HasPrefix(line, "--- ") {
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			path := trimPatchPrefix(fields[1])
			if path != "" {
				return []string{path}
			}
		}
	}
	return nil
}

func trimPatchPrefix(path string) string {
	path = strings.TrimSpace(path)
	path = strings.Trim(path, `"`)
	if path == "" || path == "/dev/null" {
		return ""
	}
	path = strings.TrimPrefix(path, "a/")
	path = strings.TrimPrefix(path, "b/")
	return filepath.Clean(filepath.FromSlash(path))
}

func validateRelativePatchPath(root, path string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}
	if filepath.IsAbs(path) {
		return fmt.Errorf("patch path %q must be relative", path)
	}
	clean := filepath.Clean(filepath.FromSlash(path))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return fmt.Errorf("patch path %q escapes the workspace", path)
	}
	parts := strings.Split(clean, string(filepath.Separator))
	for _, part := range parts {
		if strings.EqualFold(part, ".git") {
			return fmt.Errorf("patch path %q targets .git internals", path)
		}
	}
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("resolve workspace root: %w", err)
	}
	target, err := filepath.Abs(filepath.Join(rootAbs, clean))
	if err != nil {
		return fmt.Errorf("resolve patch path: %w", err)
	}
	rel, err := filepath.Rel(rootAbs, target)
	if err != nil {
		return fmt.Errorf("check patch path: %w", err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("patch path %q escapes the workspace", path)
	}
	return nil
}

func suggestedCommands(goal string) []string {
	normalized := strings.ToLower(goal)
	commands := []string{}
	if strings.Contains(normalized, "test") || strings.Contains(normalized, "fix") || strings.Contains(normalized, "bug") {
		commands = append(commands, "go test ./...")
	}
	if strings.Contains(normalized, "format") || strings.Contains(normalized, "fmt") {
		commands = append(commands, "gofmt -w .")
	}
	if strings.Contains(normalized, "build") || strings.Contains(normalized, "compile") || strings.Contains(normalized, "release") {
		commands = append(commands, "go build ./cmd/neoassist")
	}
	if len(commands) == 0 {
		commands = append(commands, "go test ./...")
		commands = append(commands, "go build ./cmd/neoassist")
	}
	return dedupeStrings(commands)
}

func fileRisk(path string) string {
	switch ext := strings.ToLower(filepath.Ext(path)); ext {
	case ".go", ".md", ".txt", ".json", ".yaml", ".yml", ".toml":
		return "low"
	case ".sh", ".ps1":
		return "medium"
	default:
		return "medium"
	}
}

func tokenize(value string) []string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.NewReplacer("-", " ", "_", " ", "/", " ", ".", " ").Replace(value)
	return strings.Fields(value)
}

func trimLine(value string) string {
	value = strings.TrimSpace(value)
	if len(value) <= 140 {
		return value
	}
	return value[:137] + "..."
}

func dedupeStrings(values []string) []string {
	items := make([]string, 0, len(values))
	seen := make(map[string]struct{})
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
		items = append(items, value)
	}
	return items
}

func (s *Service) resolveRoot() (string, error) {
	if s.root != "" {
		return s.root, nil
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("resolve workspace root: %w", err)
	}
	return discoverRoot(cwd), nil
}

func discoverRoot(start string) string {
	current, err := filepath.Abs(start)
	if err != nil {
		return start
	}
	for {
		if fileExists(filepath.Join(current, "go.mod")) || dirExists(filepath.Join(current, ".git")) {
			return current
		}
		parent := filepath.Dir(current)
		if parent == current {
			return start
		}
		current = parent
	}
}

func (s *Service) resolvePath(root, relative string) (string, error) {
	relative = strings.TrimSpace(relative)
	if relative == "" {
		return "", errors.New("file path is required")
	}
	candidate := relative
	if !filepath.IsAbs(candidate) {
		candidate = filepath.Join(root, candidate)
	}
	abs, err := filepath.Abs(candidate)
	if err != nil {
		return "", fmt.Errorf("resolve file path: %w", err)
	}
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("resolve workspace root: %w", err)
	}
	rel, err := filepath.Rel(rootAbs, abs)
	if err != nil {
		return "", fmt.Errorf("check file path: %w", err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("file %q is outside the workspace root", relative)
	}
	return abs, nil
}

func shouldSkipPath(rel string, d fs.DirEntry) bool {
	if rel == "." {
		return false
	}
	base := strings.ToLower(filepath.Base(rel))
	if base == ".git" || base == "bin" || base == "dist" || base == ".gocache" || strings.HasPrefix(base, ".neoassist-") || base == ".plugin-smoke" || base == "node_modules" || base == "vendor" {
		return true
	}
	if strings.HasSuffix(base, ".exe") || strings.HasSuffix(base, ".test") || strings.HasSuffix(base, ".out") {
		return true
	}
	if strings.HasPrefix(base, ".") && d.IsDir() {
		return true
	}
	return false
}

func isCodeFile(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".go", ".md", ".txt", ".json", ".yaml", ".yml", ".toml", ".sh", ".ps1", ".sql", ".ts", ".tsx", ".js", ".jsx", ".py":
		return true
	default:
		return false
	}
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

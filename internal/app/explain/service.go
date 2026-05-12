package explain

import (
	"regexp"
	"sort"
	"strings"
)

type Issue struct {
	ID       string
	Title    string
	Severity string
	Summary  string
	Sample   string
	Matches  int
	Causes   []string
	Fixes    []string
}

type Report struct {
	Source     string
	Issues     []Issue
	Highlights []string
}

type pattern struct {
	ID       string
	Title    string
	Severity string
	Summary  string
	Regexps  []*regexp.Regexp
	Causes   []string
	Fixes    []string
}

type Service struct {
	patterns []pattern
}

func NewService() *Service {
	return &Service{
		patterns: []pattern{
			{
				ID:       "command-not-found",
				Title:    "Command is not installed or not on PATH",
				Severity: "high",
				Summary:  "The shell could not find the executable.",
				Regexps: []*regexp.Regexp{
					regexp.MustCompile(`(?i)command not found`),
					regexp.MustCompile(`(?i)is not recognized as an internal or external command`),
					regexp.MustCompile(`(?i)get-command.+was not recognized`),
				},
				Causes: []string{
					"The tool is not installed on this machine.",
					"The executable exists but its install directory is missing from PATH.",
					"The terminal session started before PATH was updated.",
				},
				Fixes: []string{
					"Install the missing tool or correct the command name.",
					"Confirm discovery with `where <command>`, `which <command>`, or `Get-Command <command>`.",
					"Open a new terminal after changing PATH.",
				},
			},
			{
				ID:       "permission-denied",
				Title:    "Permission failure",
				Severity: "high",
				Summary:  "The process attempted to access a resource without the required permissions.",
				Regexps: []*regexp.Regexp{
					regexp.MustCompile(`(?i)permission denied`),
					regexp.MustCompile(`(?i)eacces`),
					regexp.MustCompile(`(?i)access is denied`),
				},
				Causes: []string{
					"The current user does not have read, write, or execute permission.",
					"The target file is locked or owned by another account.",
					"The command should target a user-writable directory instead of a protected system path.",
				},
				Fixes: []string{
					"Inspect permissions with `ls -la`, `Get-Acl`, or `icacls`.",
					"Correct ownership or file mode before retrying with elevated privileges.",
					"Move the operation into a project-local directory if possible.",
				},
			},
			{
				ID:       "port-conflict",
				Title:    "Port already in use",
				Severity: "medium",
				Summary:  "The application failed to start because another process already owns the requested port.",
				Regexps: []*regexp.Regexp{
					regexp.MustCompile(`(?i)address already in use`),
					regexp.MustCompile(`(?i)port .* already allocated`),
					regexp.MustCompile(`(?i)listen tcp .* bind`),
				},
				Causes: []string{
					"A previous local process is still running.",
					"Two services are configured to use the same default port.",
					"Docker or a local reverse proxy is already binding that port.",
				},
				Fixes: []string{
					"Identify the owning process with `lsof -i :<port>` or `netstat -ano | findstr :<port>`.",
					"Stop the conflicting process or change the application port.",
					"Restart the dev stack if the port should have been released already.",
				},
			},
			{
				ID:       "connection-refused",
				Title:    "Connection refused",
				Severity: "medium",
				Summary:  "A network client reached the target host but the target port was not accepting connections.",
				Regexps: []*regexp.Regexp{
					regexp.MustCompile(`(?i)connection refused`),
					regexp.MustCompile(`(?i)econnrefused`),
				},
				Causes: []string{
					"The target service is stopped or crashed.",
					"The client is using the wrong port or host.",
					"A container or local proxy has not finished starting yet.",
				},
				Fixes: []string{
					"Verify the service is listening on the expected interface and port.",
					"Check health status and recent logs from the target service.",
					"Confirm local environment variables and compose settings match the intended endpoint.",
				},
			},
			{
				ID:       "missing-file",
				Title:    "Missing file or directory",
				Severity: "medium",
				Summary:  "The command referenced a path that does not exist from the current working directory.",
				Regexps: []*regexp.Regexp{
					regexp.MustCompile(`(?i)no such file or directory`),
					regexp.MustCompile(`(?i)cannot find the path specified`),
					regexp.MustCompile(`(?i)cannot find path`),
					regexp.MustCompile(`(?i)pathnotfound`),
					regexp.MustCompile(`(?i)ENOENT`),
				},
				Causes: []string{
					"The path is misspelled or relative to a different directory.",
					"A build step that should create the file has not run yet.",
					"The file was deleted, moved, or excluded from the checkout.",
				},
				Fixes: []string{
					"Print the working directory with `pwd` or `Get-Location` and verify the relative path.",
					"List nearby files with `ls`, `dir`, or `Get-ChildItem`.",
					"Re-run the generation or install step that should produce the missing asset.",
				},
			},
			{
				ID:       "module-not-found",
				Title:    "Dependency resolution failure",
				Severity: "medium",
				Summary:  "The runtime could not load a required package or module.",
				Regexps: []*regexp.Regexp{
					regexp.MustCompile(`(?i)cannot find module`),
					regexp.MustCompile(`(?i)module not found`),
					regexp.MustCompile(`(?i)no required module provides package`),
				},
				Causes: []string{
					"The dependency is missing from the manifest or lockfile.",
					"The command was run from the wrong working directory in a multi-package repo.",
					"The local dependency cache is inconsistent with the source tree.",
				},
				Fixes: []string{
					"Confirm the dependency is declared in the correct manifest file.",
					"Reinstall or re-resolve dependencies with the package manager for the current project.",
					"Check monorepo workspace boundaries and current working directory.",
				},
			},
			{
				ID:       "docker-daemon",
				Title:    "Docker engine unavailable",
				Severity: "high",
				Summary:  "The Docker client cannot reach a running daemon.",
				Regexps: []*regexp.Regexp{
					regexp.MustCompile(`(?i)cannot connect to the docker daemon`),
					regexp.MustCompile(`(?i)error during connect`),
					regexp.MustCompile(`(?i)docker daemon is not running`),
				},
				Causes: []string{
					"Docker Desktop or the service is not running.",
					"The current Docker context points to an unavailable endpoint.",
					"Linux socket permissions are preventing access to the daemon.",
				},
				Fixes: []string{
					"Start Docker Desktop or the docker service and rerun `docker info`.",
					"Inspect contexts with `docker context ls`.",
					"On Linux, verify group membership or socket permissions for `/var/run/docker.sock`.",
				},
			},
			{
				ID:       "git-conflict",
				Title:    "Git merge conflict detected",
				Severity: "medium",
				Summary:  "Git stopped because overlapping file edits require a human decision.",
				Regexps: []*regexp.Regexp{
					regexp.MustCompile(`(?i)merge conflict`),
					regexp.MustCompile(`(?i)conflict \(content\)`),
					regexp.MustCompile(`(?i)automatic merge failed`),
				},
				Causes: []string{
					"Two branches changed the same line range or file region.",
					"A rebase or cherry-pick replayed commits onto diverged history.",
					"Generated files or lockfiles changed in multiple branches at once.",
				},
				Fixes: []string{
					"Run `git status` and resolve each conflicted file before continuing.",
					"Use `git diff --name-only --diff-filter=U` to list unresolved files.",
					"Stage resolved files and complete the merge or rebase step.",
				},
			},
			{
				ID:       "go-panic",
				Title:    "Go panic",
				Severity: "high",
				Summary:  "A Go process hit an unrecovered runtime panic and printed a stack trace.",
				Regexps: []*regexp.Regexp{
					regexp.MustCompile(`(?i)^panic:`),
					regexp.MustCompile(`(?i)goroutine \d+`),
				},
				Causes: []string{
					"Unexpected nil access, index bounds error, or explicit panic in application code.",
					"A dependency returned invalid state that was not checked before use.",
					"Error handling was skipped in a code path that assumed success.",
				},
				Fixes: []string{
					"Read the top stack frames first to find the application function that panicked.",
					"Reproduce with the smallest failing input and add a regression test.",
					"Convert brittle assumptions into explicit validation and returned errors where possible.",
				},
			},
		},
	}
}

func (s *Service) Analyze(source, content string) Report {
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	issues := make([]Issue, 0)

	for _, candidate := range s.patterns {
		matches := 0
		sample := ""
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}
			if matchesPattern(candidate.Regexps, trimmed) {
				matches++
				if sample == "" {
					sample = trimmed
				}
			}
		}
		if matches == 0 && matchesPattern(candidate.Regexps, normalized) {
			matches = 1
		}
		if matches > 0 {
			issues = append(issues, Issue{
				ID:       candidate.ID,
				Title:    candidate.Title,
				Severity: candidate.Severity,
				Summary:  candidate.Summary,
				Sample:   sample,
				Matches:  matches,
				Causes:   candidate.Causes,
				Fixes:    candidate.Fixes,
			})
		}
	}

	sort.SliceStable(issues, func(i, j int) bool {
		left := severityRank(issues[i].Severity)
		right := severityRank(issues[j].Severity)
		if left == right {
			return issues[i].Matches > issues[j].Matches
		}
		return left < right
	})

	return Report{
		Source:     source,
		Issues:     issues,
		Highlights: extractHighlights(lines),
	}
}

func matchesPattern(regexps []*regexp.Regexp, value string) bool {
	for _, expr := range regexps {
		if expr.MatchString(value) {
			return true
		}
	}
	return false
}

func severityRank(severity string) int {
	switch strings.ToLower(severity) {
	case "high":
		return 0
	case "medium":
		return 1
	default:
		return 2
	}
}

func extractHighlights(lines []string) []string {
	highlights := make([]string, 0, 3)
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		lower := strings.ToLower(trimmed)
		if strings.Contains(lower, "error") ||
			strings.Contains(lower, "failed") ||
			strings.Contains(lower, "panic") ||
			strings.Contains(lower, "denied") ||
			strings.Contains(lower, "refused") ||
			strings.Contains(lower, "exception") {
			highlights = append(highlights, trimmed)
		}
		if len(highlights) == 3 {
			return highlights
		}
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		highlights = append(highlights, trimmed)
		if len(highlights) == 3 {
			break
		}
	}
	return highlights
}

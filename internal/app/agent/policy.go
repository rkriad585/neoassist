package agent

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

const (
	ApprovalManual   = "manual"
	ApprovalSafeAuto = "safe-auto"
	ApprovalFullAuto = "full-auto"
)

var (
	ErrApprovalRequired    = errors.New("command requires approval")
	ErrApprovalDenied      = errors.New("command approval was denied")
	ErrCommandDeniedPolicy = errors.New("command denied by agent policy")
)

type ApprovalPolicy struct {
	Mode          string
	AllowPatterns []string
	DenyPatterns  []string
}

type CommandAssessment struct {
	Command          string
	Risk             string
	Category         string
	Reasons          []string
	ApprovalMode     string
	RequiresApproval bool
	Allowed          bool
	Denied           bool
	MatchedPattern   string
	MutatesWorkspace bool
	UsesNetwork      bool
	Destructive      bool
}

type ApprovalRequest struct {
	StepIndex  int
	Step       Step
	Assessment CommandAssessment
}

type ApprovalDecision struct {
	Approved bool
	Reason   string
}

type Approver func(ctx context.Context, request ApprovalRequest) (ApprovalDecision, error)

func DefaultApprovalPolicy() ApprovalPolicy {
	return ApprovalPolicy{Mode: ApprovalSafeAuto}
}

func NormalizeApprovalMode(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case ApprovalManual:
		return ApprovalManual
	case ApprovalFullAuto:
		return ApprovalFullAuto
	case ApprovalSafeAuto, "":
		return ApprovalSafeAuto
	default:
		return ApprovalSafeAuto
	}
}

func NormalizeApprovalPolicy(policy ApprovalPolicy) ApprovalPolicy {
	policy.Mode = NormalizeApprovalMode(policy.Mode)
	policy.AllowPatterns = compactPatternList(policy.AllowPatterns)
	policy.DenyPatterns = compactPatternList(policy.DenyPatterns)
	return policy
}

func AssessCommand(command string, policy ApprovalPolicy) CommandAssessment {
	policy = NormalizeApprovalPolicy(policy)
	assessment := classifyCommand(command)
	assessment.ApprovalMode = policy.Mode

	if pattern := firstMatchingPattern(policy.DenyPatterns, command); pattern != "" {
		assessment.Denied = true
		assessment.MatchedPattern = pattern
		assessment.RequiresApproval = false
		assessment.Reasons = append(assessment.Reasons, fmt.Sprintf("Denied by policy pattern %q.", pattern))
		return assessment
	}
	if pattern := firstMatchingPattern(policy.AllowPatterns, command); pattern != "" {
		assessment.Allowed = true
		assessment.MatchedPattern = pattern
		assessment.RequiresApproval = false
		assessment.Reasons = append(assessment.Reasons, fmt.Sprintf("Allowed by policy pattern %q.", pattern))
		return assessment
	}

	switch policy.Mode {
	case ApprovalManual:
		assessment.RequiresApproval = true
		assessment.Reasons = append(assessment.Reasons, "Manual approval mode requires confirmation before every command.")
	case ApprovalFullAuto:
		assessment.RequiresApproval = false
		assessment.Reasons = append(assessment.Reasons, "Full-auto approval mode allows validated commands unless denied by policy.")
	default:
		assessment.RequiresApproval = assessment.Risk != "low"
		if assessment.RequiresApproval {
			assessment.Reasons = append(assessment.Reasons, "Safe-auto mode requires approval for medium and high risk commands.")
		} else {
			assessment.Reasons = append(assessment.Reasons, "Safe-auto mode allows low risk commands without prompting.")
		}
	}
	return assessment
}

func classifyCommand(command string) CommandAssessment {
	lower := strings.ToLower(strings.TrimSpace(command))
	assessment := CommandAssessment{
		Command:  strings.TrimSpace(command),
		Risk:     "low",
		Category: "read",
	}
	if lower == "" {
		assessment.Risk = "medium"
		assessment.Category = "unknown"
		assessment.Reasons = append(assessment.Reasons, "Empty commands cannot be classified as safe.")
		return assessment
	}

	if hasShellControl(lower) {
		assessment.Risk = maxRisk(assessment.Risk, "medium")
		assessment.Category = "compound"
		assessment.Reasons = append(assessment.Reasons, "Command uses shell control, pipes, or redirection.")
		if strings.Contains(lower, ">") {
			assessment.MutatesWorkspace = true
			assessment.Reasons = append(assessment.Reasons, "Output redirection can write files.")
		}
	}
	if matchesAny(lower, destructiveCommandPatterns()) {
		assessment.Risk = "high"
		assessment.Category = "destructive"
		assessment.Destructive = true
		assessment.MutatesWorkspace = true
		assessment.Reasons = append(assessment.Reasons, "Command matches a destructive operation pattern.")
	}
	if matchesAny(lower, networkCommandPatterns()) {
		assessment.Risk = maxRisk(assessment.Risk, "medium")
		if assessment.Category == "read" {
			assessment.Category = "network"
		}
		assessment.UsesNetwork = true
		assessment.Reasons = append(assessment.Reasons, "Command may contact external services or remote infrastructure.")
	}
	if matchesAny(lower, writeCommandPatterns()) {
		assessment.Risk = maxRisk(assessment.Risk, "medium")
		if assessment.Category == "read" || assessment.Category == "network" {
			assessment.Category = "write"
		}
		assessment.MutatesWorkspace = true
		assessment.Reasons = append(assessment.Reasons, "Command may modify files, dependencies, containers, or repository state.")
	}
	if matchesAny(lower, deployCommandPatterns()) {
		assessment.Risk = maxRisk(assessment.Risk, "high")
		assessment.Category = "deploy"
		assessment.UsesNetwork = true
		assessment.MutatesWorkspace = true
		assessment.Reasons = append(assessment.Reasons, "Command may change remote infrastructure or publish artifacts.")
	}
	if len(assessment.Reasons) == 0 {
		if isKnownReadOnlyCommand(lower) {
			assessment.Reasons = append(assessment.Reasons, "Command matches a known read-only inspection pattern.")
		} else {
			assessment.Risk = "medium"
			assessment.Category = "unknown"
			assessment.Reasons = append(assessment.Reasons, "Command is not in the read-only allowlist, so NeoAssist treats it as requiring review.")
		}
	}
	return assessment
}

func riskForCommand(command string) string {
	return AssessCommand(command, DefaultApprovalPolicy()).Risk
}

func maxRisk(left, right string) string {
	ranks := map[string]int{"low": 1, "medium": 2, "high": 3}
	left = normalizeRisk(left)
	right = normalizeRisk(right)
	if ranks[right] > ranks[left] {
		return right
	}
	return left
}

func hasShellControl(command string) bool {
	return strings.Contains(command, "|") ||
		strings.Contains(command, "&&") ||
		strings.Contains(command, "||") ||
		strings.Contains(command, ";") ||
		strings.Contains(command, ">")
}

func destructiveCommandPatterns() []string {
	return []string{
		"rm ", "rm -", "remove-item", " del ", "erase ", "rmdir ", "rd /", "shred ",
		"git reset --hard", "git clean", "docker system prune", "docker volume rm",
		"kubectl delete", "terraform destroy", "drop database", "drop table", "truncate table",
		"format ", "mkfs", "diskpart", "chmod -r 777", "takeown ",
	}
}

func writeCommandPatterns() []string {
	return []string{
		"gofmt -w", "go mod tidy", "npm install", "npm ci", "pnpm install", "yarn install",
		"pip install", "python -m venv", "git add", "git commit", "git merge", "git rebase",
		"git checkout", "git switch", "mkdir", "new-item", "set-content", "out-file",
		"docker compose up", "docker build", "docker run", "code patch apply",
	}
}

func networkCommandPatterns() []string {
	return []string{
		"curl ", "wget ", "invoke-webrequest", " iwr ", "git pull", "git fetch", "git clone",
		"docker pull", "docker login", "npm publish", "pip install", "ssh ", "scp ",
	}
}

func deployCommandPatterns() []string {
	return []string{
		"git push", "docker push", "kubectl apply", "kubectl rollout", "helm upgrade",
		"terraform apply", "pulumi up", "vercel deploy", "netlify deploy", "fly deploy",
	}
}

func matchesAny(command string, patterns []string) bool {
	padded := " " + command + " "
	for _, pattern := range patterns {
		pattern = strings.ToLower(strings.TrimSpace(pattern))
		if pattern == "" {
			continue
		}
		if strings.Contains(command, pattern) || strings.Contains(padded, " "+pattern) {
			return true
		}
	}
	return false
}

func isKnownReadOnlyCommand(command string) bool {
	readOnlyPrefixes := []string{
		"git status", "git diff", "git log", "git branch", "git show",
		"docker ps", "docker info", "docker logs", "docker images", "docker compose ps",
		"go test", "go version", "go env", "go list", "npm test", "npm run",
		"pwd", "ls", "dir", "cat", "type", "where", "which", "echo",
		"get-location", "get-childitem", "get-content", "get-command", "select-string",
	}
	for _, prefix := range readOnlyPrefixes {
		if command == prefix || strings.HasPrefix(command, prefix+" ") {
			return true
		}
	}
	return false
}

func firstMatchingPattern(patterns []string, command string) string {
	for _, pattern := range compactPatternList(patterns) {
		if commandPatternMatches(pattern, command) {
			return pattern
		}
	}
	return ""
}

func commandPatternMatches(pattern, command string) bool {
	pattern = strings.ToLower(strings.TrimSpace(pattern))
	command = strings.ToLower(strings.TrimSpace(command))
	if pattern == "" || command == "" {
		return false
	}
	if strings.Contains(pattern, "*") {
		expr := regexp.QuoteMeta(pattern)
		expr = strings.ReplaceAll(expr, `\*`, ".*")
		matched, err := regexp.MatchString("^"+expr+"$", command)
		return err == nil && matched
	}
	return strings.Contains(command, pattern)
}

func compactPatternList(values []string) []string {
	items := make([]string, 0, len(values))
	seen := make(map[string]struct{})
	for _, value := range values {
		for _, item := range strings.Split(value, ",") {
			item = strings.TrimSpace(item)
			if item == "" {
				continue
			}
			key := strings.ToLower(item)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			items = append(items, item)
		}
	}
	return items
}

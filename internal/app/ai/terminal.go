package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"neoassist/internal/app/suggest"
)

type TerminalPlanInput struct {
	Goal             string
	Shell            string
	WorkingDirectory string
	Suggestions      []suggest.Suggestion
}

type TerminalPlanStep struct {
	Command string `json:"command"`
	Reason  string `json:"reason"`
	Risk    string `json:"risk"`
}

type TerminalPlan struct {
	Summary    string             `json:"summary"`
	Confidence string             `json:"confidence"`
	Warnings   []string           `json:"warnings,omitempty"`
	Steps      []TerminalPlanStep `json:"steps"`
}

type TerminalRepairInput struct {
	Goal             string
	Command          string
	Shell            string
	WorkingDirectory string
	ExitCode         int
	Stdout           string
	Stderr           string
}

type TerminalRepair struct {
	Summary  string             `json:"summary"`
	Causes   []string           `json:"causes,omitempty"`
	Warnings []string           `json:"warnings,omitempty"`
	Steps    []TerminalPlanStep `json:"steps"`
}

func (s *Service) PlanTerminalTask(ctx context.Context, input TerminalPlanInput) (TerminalPlan, error) {
	lines := make([]string, 0, len(input.Suggestions))
	for _, item := range input.Suggestions {
		lines = append(lines, fmt.Sprintf("- [%s] %s | %s | %s", item.Type, item.Command, item.Detail, item.Reason))
	}

	prompt := fmt.Sprintf(
		`Goal: %s
Shell: %s
Working directory: %s

Local command context:
%s

Return strict JSON only using this schema:
{
  "summary": "short operator summary",
  "confidence": "high|medium|low",
  "warnings": ["optional warning"],
  "steps": [
    {
      "command": "single independently runnable shell command",
      "reason": "why this command is useful",
      "risk": "low|medium|high"
    }
  ]
}

Rules:
- Each step must be independently runnable from the same working directory.
- Do not rely on cd, exported variables, or state from previous steps.
- Prefer concrete commands over explanations.
- Keep to at most 3 steps.
- If a command would be destructive, mark risk as high and mention it in warnings.
- If local command context already contains a strong match, prefer it over inventing a new workflow.`,
		input.Goal,
		input.Shell,
		firstNonEmpty(input.WorkingDirectory, "."),
		fallbackList(lines, "- none"),
	)
	system := "You are NeoAssist's structured terminal agent planner. Return strict JSON only."
	response, err := s.generate(ctx, prompt, system)
	if err != nil {
		return TerminalPlan{}, err
	}

	var plan TerminalPlan
	if err := decodeStructuredResponse(response.Text, &plan); err != nil {
		return TerminalPlan{}, err
	}
	plan.Summary = strings.TrimSpace(plan.Summary)
	plan.Confidence = normalizeConfidence(plan.Confidence)
	plan.Warnings = compactLines(plan.Warnings)
	plan.Steps = compactPlanSteps(plan.Steps)
	if len(plan.Steps) == 0 {
		return TerminalPlan{}, fmt.Errorf("AI planner returned no executable steps")
	}
	return plan, nil
}

func (s *Service) RepairTerminalTask(ctx context.Context, input TerminalRepairInput) (TerminalRepair, error) {
	prompt := fmt.Sprintf(
		`Failed goal: %s
Command: %s
Shell: %s
Working directory: %s
Exit code: %d

STDOUT:
%s

STDERR:
%s

Return strict JSON only using this schema:
{
  "summary": "short failure summary",
  "causes": ["probable cause"],
  "warnings": ["optional warning"],
  "steps": [
    {
      "command": "single independently runnable shell command",
      "reason": "why this command helps diagnose or fix the failure",
      "risk": "low|medium|high"
    }
  ]
}

Rules:
- Each step must be independently runnable from the same working directory.
- Prefer diagnosis or minimally invasive fix commands first.
- Keep to at most 3 steps.
- Do not invent files, services, or commands that are not supported by the evidence in the output.`,
		firstNonEmpty(input.Goal, "(unspecified)"),
		input.Command,
		input.Shell,
		firstNonEmpty(input.WorkingDirectory, "."),
		input.ExitCode,
		compactOutput(input.Stdout),
		compactOutput(input.Stderr),
	)
	system := "You are NeoAssist's structured terminal repair agent. Return strict JSON only."
	response, err := s.generate(ctx, prompt, system)
	if err != nil {
		return TerminalRepair{}, err
	}

	var repair TerminalRepair
	if err := decodeStructuredResponse(response.Text, &repair); err != nil {
		return TerminalRepair{}, err
	}
	repair.Summary = strings.TrimSpace(repair.Summary)
	repair.Causes = compactLines(repair.Causes)
	repair.Warnings = compactLines(repair.Warnings)
	repair.Steps = compactPlanSteps(repair.Steps)
	if len(repair.Steps) == 0 {
		return TerminalRepair{}, fmt.Errorf("AI repair planner returned no executable steps")
	}
	return repair, nil
}

func decodeStructuredResponse(raw string, target any) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fmt.Errorf("AI provider returned an empty response")
	}

	if strings.HasPrefix(raw, "```") {
		raw = strings.TrimPrefix(raw, "```json")
		raw = strings.TrimPrefix(raw, "```")
		raw = strings.TrimSuffix(raw, "```")
		raw = strings.TrimSpace(raw)
	}

	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start >= 0 && end > start {
		raw = raw[start : end+1]
	}

	if err := json.Unmarshal([]byte(raw), target); err != nil {
		return fmt.Errorf("parse structured AI response: %w", err)
	}
	return nil
}

func compactLines(values []string) []string {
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

func compactPlanSteps(values []TerminalPlanStep) []TerminalPlanStep {
	items := make([]TerminalPlanStep, 0, len(values))
	seen := make(map[string]struct{})
	for _, value := range values {
		value.Command = strings.TrimSpace(value.Command)
		value.Reason = strings.TrimSpace(value.Reason)
		value.Risk = normalizeRisk(value.Risk)
		if value.Command == "" {
			continue
		}
		key := strings.ToLower(value.Command)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		items = append(items, value)
	}
	return items
}

func normalizeConfidence(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "high", "medium", "low":
		return strings.ToLower(strings.TrimSpace(value))
	default:
		return "medium"
	}
}

func normalizeRisk(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "high", "medium", "low":
		return strings.ToLower(strings.TrimSpace(value))
	default:
		return "medium"
	}
}

func compactOutput(value string) string {
	value = strings.TrimSpace(value)
	if len(value) <= 5000 {
		return value
	}
	return value[:5000]
}

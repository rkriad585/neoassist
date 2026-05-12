package ai

import (
	"context"
	"fmt"
	"strings"

	codeapp "neoassist/internal/app/code"
)

type CodePlanInput struct {
	Goal          string
	WorkspaceRoot string
	RepoMap       codeapp.RepoMap
	Matches       []codeapp.SearchMatch
	Files         []codeapp.FileStat
}

func (s *Service) PlanCodeChange(ctx context.Context, input codeapp.PlanInput) (codeapp.DraftPlan, error) {
	return s.planCodeChange(ctx, CodePlanInput{
		Goal:          input.Goal,
		WorkspaceRoot: input.WorkspaceRoot,
		RepoMap:       input.RepoMap,
		Matches:       input.Matches,
		Files:         input.Files,
	})
}

func (s *Service) planCodeChange(ctx context.Context, input CodePlanInput) (codeapp.DraftPlan, error) {
	files := make([]string, 0, len(input.Files))
	for _, file := range input.Files {
		files = append(files, fmt.Sprintf("- %s (%s, %d bytes)", file.Path, file.Extension, file.Size))
	}
	matches := make([]string, 0, len(input.Matches))
	for _, match := range input.Matches {
		matches = append(matches, fmt.Sprintf("- %s:%d %s", match.Path, match.Line, match.Snippet))
	}

	prompt := fmt.Sprintf(
		`Goal: %s
Workspace root: %s
Repo summary: %d files, %d bytes
Top files:
%s

Content matches:
%s

Return strict JSON only using this schema:
{
  "goal": "repeat the goal",
  "summary": "short code change summary",
  "files": [
    {
      "path": "relative/file.go",
      "reason": "why this file matters",
      "risk": "low|medium|high"
    }
  ],
  "commands": ["single shell command"],
  "risks": ["brief risk"],
  "matches": [
    {
      "path": "relative/file.go",
      "line": 1,
      "snippet": "matching snippet"
    }
  ]
}

Rules:
- Prefer the smallest useful set of files.
- Keep commands limited to inspection, formatting, test, and build steps.
- Do not invent files that are not present in the repo map or matched content.
- If the repo is not a Go project, still return a practical workspace-aware plan.
- Keep the response short and operational.`,
		input.Goal,
		firstNonEmpty(input.WorkspaceRoot, "."),
		input.RepoMap.TotalFiles,
		input.RepoMap.TotalBytes,
		fallbackList(files, "- none"),
		fallbackList(matches, "- none"),
	)
	system := "You are NeoAssist's structured code agent planner. Return strict JSON only."
	response, err := s.generate(ctx, prompt, system)
	if err != nil {
		return codeapp.DraftPlan{}, err
	}

	var plan codeapp.DraftPlan
	if err := decodeStructuredResponse(response.Text, &plan); err != nil {
		return codeapp.DraftPlan{}, err
	}
	plan.Goal = strings.TrimSpace(plan.Goal)
	plan.Summary = strings.TrimSpace(plan.Summary)
	plan.Files = compactCodeSuggestions(plan.Files)
	plan.Commands = compactLines(plan.Commands)
	plan.Risks = compactLines(plan.Risks)
	plan.Matches = compactCodeMatches(plan.Matches)
	if plan.Goal == "" {
		plan.Goal = input.Goal
	}
	if len(plan.Files) == 0 && len(input.Files) > 0 {
		plan.Files = []codeapp.FileSuggestion{{
			Path:   input.Files[0].Path,
			Reason: "Most relevant file from the local repo map.",
			Risk:   "low",
		}}
	}
	if len(plan.Commands) == 0 {
		plan.Commands = []string{"go test ./..."}
	}
	if len(plan.Risks) == 0 {
		plan.Risks = []string{"Validate any proposed edits with tests before applying them."}
	}
	plan.UsedAI = true
	return plan, nil
}

func compactCodeSuggestions(values []codeapp.FileSuggestion) []codeapp.FileSuggestion {
	items := make([]codeapp.FileSuggestion, 0, len(values))
	seen := make(map[string]struct{})
	for _, value := range values {
		value.Path = strings.TrimSpace(value.Path)
		value.Reason = strings.TrimSpace(value.Reason)
		value.Risk = normalizeRisk(value.Risk)
		if value.Path == "" {
			continue
		}
		key := strings.ToLower(value.Path)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		items = append(items, value)
	}
	if len(items) > 5 {
		items = items[:5]
	}
	return items
}

func compactCodeMatches(values []codeapp.SearchMatch) []codeapp.SearchMatch {
	items := make([]codeapp.SearchMatch, 0, len(values))
	seen := make(map[string]struct{})
	for _, value := range values {
		value.Path = strings.TrimSpace(value.Path)
		value.Snippet = strings.TrimSpace(value.Snippet)
		if value.Path == "" {
			continue
		}
		key := fmt.Sprintf("%s:%d", strings.ToLower(value.Path), value.Line)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		items = append(items, value)
	}
	if len(items) > 8 {
		items = items[:8]
	}
	return items
}

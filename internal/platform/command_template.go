package platform

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var positionalPlaceholderPattern = regexp.MustCompile(`\{(\d+)(:raw)?\}`)

func ResolveCommandTemplate(command, shell string, args []string) (string, error) {
	command = strings.TrimSpace(command)
	if command == "" {
		return "", fmt.Errorf("command template cannot be empty")
	}

	recognized := false
	if strings.Contains(command, "{args}") {
		command = strings.ReplaceAll(command, "{args}", JoinQuotedArgs(shell, args))
		recognized = true
	}
	if strings.Contains(command, "{all}") {
		command = strings.ReplaceAll(command, "{all}", JoinQuotedArgs(shell, args))
		recognized = true
	}
	if strings.Contains(command, "{args:raw}") {
		command = strings.ReplaceAll(command, "{args:raw}", strings.Join(args, " "))
		recognized = true
	}
	if strings.Contains(command, "{all:raw}") {
		command = strings.ReplaceAll(command, "{all:raw}", strings.Join(args, " "))
		recognized = true
	}

	matches := positionalPlaceholderPattern.FindAllStringSubmatch(command, -1)
	for _, match := range matches {
		recognized = true
		position, _ := strconv.Atoi(match[1])
		if position <= 0 {
			return "", fmt.Errorf("template placeholders are 1-based; received {%d}", position)
		}
		if position > len(args) {
			return "", fmt.Errorf("missing required argument %d for command template", position)
		}

		replacement := QuoteArg(shell, args[position-1])
		if strings.HasSuffix(match[0], ":raw}") {
			replacement = args[position-1]
		}
		command = strings.ReplaceAll(command, match[0], replacement)
	}

	if len(args) > 0 && !recognized {
		command = command + " " + JoinQuotedArgs(shell, args)
	}

	return strings.TrimSpace(command), nil
}

func JoinQuotedArgs(shell string, args []string) string {
	quoted := make([]string, 0, len(args))
	for _, arg := range args {
		quoted = append(quoted, QuoteArg(shell, arg))
	}
	return strings.Join(quoted, " ")
}

func QuoteArg(shell, value string) string {
	normalized := strings.ToLower(strings.TrimSpace(shell))
	normalized = strings.TrimSuffix(filepath.Base(normalized), ".exe")

	switch normalized {
	case "powershell", "pwsh":
		return "'" + strings.ReplaceAll(value, "'", "''") + "'"
	case "cmd":
		return `"` + strings.ReplaceAll(value, `"`, `\"`) + `"`
	default:
		return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
	}
}

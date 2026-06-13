package banner

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"neoassist/internal/version"
)

const width = 56
const projectName = "neoassist"

func padRight(s string, n int) string {
	w := utf8.RuneCountInString(s)
	if w >= n {
		return s
	}
	return s + strings.Repeat(" ", n-w)
}

func line(parts ...string) string {
	inner := strings.Join(parts, "")
	return "│" + padRight(inner, width-2) + "│"
}

func String() string {
	v := version.Version
	c := version.Commit

	center := " " + projectName + " "
	titlePad := width - 2 - utf8.RuneCountInString(center)
	left := titlePad / 2
	right := titlePad - left

	top := "╭" + strings.Repeat("─", left) + center + strings.Repeat("─", right) + "╮"
	bot := "╰" + strings.Repeat("─", width-2) + "╯"

	lines := []string{
		top,
		line("      Author : RK Riad Khan"),
		line("      Version: " + v),
		line("      Commit : " + c),
		line("      GitHub : rkriad585/" + projectName),
		bot,
	}
	return strings.Join(lines, "\n")
}

func Print() {
	fmt.Println(String())
}

package internal

import (
	"fmt"
	"strings"
)

func Format(diff []Diff, format string) string {
	switch format {
	default:
		return stylishFormatter(diff)
	}
}

func stylishFormatter(diff []Diff) string {
	var b strings.Builder
	b.WriteString("{\n")

	for _, v := range diff {
		switch v.Type {
		case "added":
			b.WriteString(fmt.Sprintf("  + %s: %v\n", v.Key, v.CurrValue))
		case "removed":
			b.WriteString(fmt.Sprintf("  - %s: %v\n", v.Key, v.PrevValue))
		case "changed":
			b.WriteString(fmt.Sprintf("  - %s: %v\n", v.Key, v.PrevValue))
			b.WriteString(fmt.Sprintf("  + %s: %v\n", v.Key, v.CurrValue))
		default:
			b.WriteString(fmt.Sprintf("    %s: %v\n", v.Key, v.CurrValue))
		}
	}

	b.WriteString("}")
	return b.String()
}

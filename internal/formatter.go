package internal

import (
	"cmp"
	"fmt"
	"strings"
)

func Formatter(diff DiffNode, format string) string {
	switch format {
	default:
		return stylishFormatter(diff)
	}
}

const doubleSpace = "  "

type Box struct {
	depth       int
	sign        string
	key         string
	value       any
	hasChildren bool
}

func (b *Box) string() string {
	offset := strings.Repeat(doubleSpace, b.depth*2-1)
	if b.hasChildren {
		return fmt.Sprintf("%s%s %s: ", offset, b.sign, b.key)
	}
	return fmt.Sprintf("%s%s %s: %v\n", offset, b.sign, b.key, cmp.Or(b.value, "null"))
}

func stylishFormatter(diff DiffNode) string {
	var b strings.Builder
	var walk func(DiffNode, int)

	walk = func(node DiffNode, n int) {
		var boxes []Box
		bx := Box{depth: n, key: node.Key, hasChildren: node.Children != nil}

		if node.Type == "removed" || node.Type == "changed" {
			bx.sign = "-"
			bx.value = node.PrevValue
			boxes = append(boxes, bx)
		}

		if node.Type == "added" || node.Type == "changed" {
			bx.sign = "+"
			bx.value = node.CurrValue
			boxes = append(boxes, bx)
		}

		if node.Type == "unchanged" {
			bx.sign = " "
			bx.value = node.PrevValue
			boxes = append(boxes, bx)
		}

		for _, box := range boxes {
			b.WriteString(box.string())
		}

		if node.Children != nil {
			b.WriteString("{\n")
			for _, c := range node.Children {
				walk(c, n+1)
			}
			b.WriteString(strings.Repeat(doubleSpace, n*2))
			b.WriteString("}\n")
		}
	}
	walk(diff, 0)

	return b.String()
}

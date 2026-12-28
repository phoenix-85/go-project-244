package internal

import (
	"maps"
	"slices"
)

type Diff struct {
	Key       string
	PrevValue any
	CurrValue any
	Type      string
}

func Differ(data1, data2 map[string]any) (out []Diff) {
	keys := slices.Concat(
		slices.Collect(maps.Keys(data1)),
		slices.Collect(maps.Keys(data2)),
	)
	slices.Sort(keys)

	uniques := slices.Compact(keys)

	for _, k := range uniques {
		v1 := data1[k]
		v2 := data2[k]

		switch {
		case v1 == nil:
			out = append(out, Diff{Key: k, PrevValue: v1, CurrValue: v2, Type: "added"})
		case v2 == nil:
			out = append(out, Diff{Key: k, PrevValue: v1, CurrValue: v2, Type: "removed"})
		case v1 == v2:
			out = append(out, Diff{Key: k, PrevValue: v1, CurrValue: v2, Type: "notchanged"})
		default:
			out = append(out, Diff{Key: k, PrevValue: v1, CurrValue: v2, Type: "changed"})
		}
	}

	return out
}

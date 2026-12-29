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

type DiffNode struct {
	Diff
	Children []DiffNode
}

func Differ(data1, data2 map[string]any) DiffNode {
	return getDiff(data1, data2)
}

func getSortedUniqueKeys(m1, m2 map[string]any) []string {
	keys := slices.Concat(
		slices.Collect(maps.Keys(m1)),
		slices.Collect(maps.Keys(m2)),
	)
	slices.Sort(keys)
	return slices.Compact(keys)
}

func getDiff(m1, m2 map[string]any) (out DiffNode) {
	for _, k := range getSortedUniqueKeys(m1, m2) {
		v1, ok1 := m1[k]
		v2, ok2 := m2[k]

		map1, isMap1 := v1.(map[string]any)
		map2, isMap2 := v2.(map[string]any)

		switch {
		case isMap1 && isMap2:
			node := getDiff(map1, map2)
			node.Key = k
			node.Type = "unchanged"
			out.Children = append(out.Children, node)
		case isMap1:
			node := getDiff(map1, map1)
			node.Key = k
			node.Type = "removed"
			out.Children = append(out.Children, node)
		case isMap2:
			node := getDiff(map2, map2)
			node.Key = k
			node.Type = "added"
			out.Children = append(out.Children, node)
		case !ok1:
			out.Children = append(out.Children, DiffNode{Key: k, CurrValue: v2, Type: "added"})
		case !ok2:
			out.Children = append(out.Children, DiffNode{Key: k, PrevValue: v1, Type: "removed"})
		case v1 == v2:
			out.Children = append(out.Children, DiffNode{Key: k, PrevValue: v1, CurrValue: v2, Type: "unchanged"})
		default:
			out.Children = append(out.Children, DiffNode{Key: k, PrevValue: v1, CurrValue: v2, Type: "changed"})
		}
	}

	return out
}

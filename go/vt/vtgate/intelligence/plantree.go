package intelligence

import (
	"hash/fnv"
	"strconv"
	"strings"
)

type PlanNode struct {
	Operator string
	Route    string
	Children []*PlanNode
}

func PlanFingerprint(n *PlanNode) uint64 {
	h := fnv.New64a()
	var walk func(*PlanNode)
	walk = func(x *PlanNode) {
		if x == nil {
			return
		}
		h.Write([]byte(strings.ToLower(x.Operator)))
		h.Write([]byte("|" + strings.ToLower(x.Route) + "|" + strconv.Itoa(len(x.Children))))
		for _, c := range x.Children {
			walk(c)
		}
	}
	walk(n)
	return h.Sum64()
}
func PlanRoutingRegression(old, new *PlanNode) bool { return route(old) != route(new) }
func route(n *PlanNode) string {
	if n == nil {
		return ""
	}
	if n.Route != "" {
		return n.Route
	}
	var b strings.Builder
	b.WriteString(n.Operator)
	for _, c := range n.Children {
		b.WriteString("/")
		b.WriteString(route(c))
	}
	return b.String()
}

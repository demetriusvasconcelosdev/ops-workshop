package adapters

import (
	"errors"
	"gopkg.in/yaml.v3"
	"io"
	"strings"
)

type YAML struct{}

func clean(n *yaml.Node, depth int) bool {
	if depth > 50 || n.Anchor != "" || n.Kind == yaml.AliasNode {
		return false
	}
	for _, child := range n.Content {
		if !clean(child, depth+1) {
			return false
		}
	}
	return true
}
func (YAML) Parse(s string) (any, error) {
	dec := yaml.NewDecoder(strings.NewReader(s))
	var n yaml.Node
	if dec.Decode(&n) != nil || !clean(&n, 0) || dec.Decode(new(yaml.Node)) != io.EOF {
		return nil, errors.New("documento inválido")
	}
	var v any
	e := n.Decode(&v)
	return v, e
}

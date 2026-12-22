package domain

import (
	"encoding/json"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

type Lab struct {
	Title   string         `json:"title"`
	Prompt  string         `json:"prompt"`
	Hint    string         `json:"hint"`
	Starter string         `json:"starter"`
	Rules   map[string]any `json:"rules,omitempty"`
}
type Check struct {
	Path string `json:"path"`
	OK   bool   `json:"ok"`
}
type Result struct {
	Passed bool    `json:"passed"`
	Checks []Check `json:"checks"`
}

func get(v any, path string) any {
	for _, part := range strings.Split(path, ".") {
		switch data := v.(type) {
		case map[string]any:
			v = data[part]
		case []any:
			i, e := strconv.Atoi(part)
			if e != nil || i < 0 || i >= len(data) {
				return nil
			}
			v = data[i]
		default:
			return nil
		}
	}
	return v
}
func (l Lab) Evaluate(value any) Result {
	r := Result{Passed: len(l.Rules) > 0}
	paths := make([]string, 0, len(l.Rules))
	for k := range l.Rules {
		paths = append(paths, k)
	}
	sort.Strings(paths)
	for _, path := range paths {
		expected := l.Rules[path]
		if n, ok := expected.(json.Number); ok {
			expected, _ = strconv.Atoi(n.String())
		}
		ok := reflect.DeepEqual(get(value, path), expected)
		r.Checks = append(r.Checks, Check{path, ok})
		r.Passed = r.Passed && ok
	}
	return r
}

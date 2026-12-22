package main

import (
	"strings"
	"testing"
)

func TestLessons(t *testing.T) {
	course, e := load(source)
	if e != nil {
		t.Fatal(e)
	}
	fix := strings.NewReplacer("image: nginx\n", "image: nginx:1.27-alpine\n", "8080:80", "127.0.0.1:8080:80", "replicas: 1", "replicas: 3", "app: web", "app: oficina", "NodePort", "ClusterIP", "targetPort: 8000", "targetPort: 80")
	for i, l := range course.Catalog() {
		if r, _ := course.Check(i, l.Starter); r.Passed {
			t.Fatal(i)
		}
		if r, e := course.Check(i, fix.Replace(l.Starter)); e != nil || !r.Passed {
			t.Fatal(i, r, e)
		}
	}
}
func TestBadInput(t *testing.T) {
	c, _ := load(source)
	for _, s := range []string{"x: [", "x: &a [*a]", strings.Repeat("x", 6001), "x: 1\n---\nx: 2"} {
		if _, e := c.Check(0, s); e == nil {
			t.Fatal(s)
		}
	}
}

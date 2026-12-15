package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestPersist(t *testing.T) {
	dir := t.TempDir()
	id := strings.Repeat("a", 64)
	v := map[string]string{id: "资料库"}
	raw, _ := json.Marshal(v)
	get := func() reply { return serve(dir, request{Path: api, Method: "GET"}) }
	put := func(tag string, b []byte) reply {
		return serve(dir, request{Path: api, Method: "PUT", Headers: map[string][]string{"If-Match": {tag}}, Body: b})
	}
	first := get()
	if first.StatusCode != 200 {
		t.Fatal(first)
	}
	tag := first.Headers.Get("ETag")
	if put(tag, raw).StatusCode != 200 || string(get().Body) != string(raw) {
		t.Fatal("persist")
	}
	if put(tag, []byte(`{}`)).StatusCode != 412 {
		t.Fatal("stale")
	}
	for _, bad := range []string{`null`, `{"plain":"bad"}`, `{"` + id + `":""}`, `[]`} {
		if put(get().Headers.Get("ETag"), []byte(bad)).StatusCode != 400 {
			t.Fatal("invalid")
		}
	}
	if string(get().Body) != string(raw) {
		t.Fatal("invalid write")
	}
	info, err := os.Stat(dir + "/remarks.json")
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("mode")
	}
	if put(get().Headers.Get("ETag"), []byte(`{}`)).StatusCode != 200 {
		t.Fatal("delete")
	}
}

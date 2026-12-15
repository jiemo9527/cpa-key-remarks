package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

const api = "/v0/management/plugins/key-remarks/names"
const page = "/v0/resource/plugins/key-remarks/settings"

type request struct {
	Method, Path string
	Body         []byte
	Headers      http.Header
}
type reply struct {
	StatusCode int
	Headers    http.Header
	Body       []byte
}

var mu sync.Mutex
var scope = regexp.MustCompile(`^[0-9a-f]{64}$`)

func valid(b []byte) bool {
	var m map[string]string
	if len(b) > 512*1024 || !utf8.Valid(b) || json.Unmarshal(b, &m) != nil || m == nil || len(m) > 2000 {
		return false
	}
	for k, v := range m {
		if !scope.MatchString(k) || strings.TrimSpace(v) != v || v == "" || utf8.RuneCountInString(v) > 80 || strings.IndexFunc(v, unicode.IsControl) >= 0 {
			return false
		}
	}
	return true
}
func save(dir string, b []byte) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".pending-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), filepath.Join(dir, "remarks.json"))
}
func response(b []byte) reply {
	h := http.Header{}
	h.Set("Content-Type", "application/json")
	h.Set("Cache-Control", "no-store")
	h.Set("ETag", fmt.Sprintf(`"%x"`, sha256.Sum256(b)))
	return reply{200, h, b}
}
func fail(n int) reply {
	r := response([]byte(`{"error":"request_failed"}`))
	r.StatusCode = n
	return r
}
func serve(dir string, q request) reply {
	if q.Path != api {
		return fail(404)
	}
	mu.Lock()
	defer mu.Unlock()
	b, err := os.ReadFile(filepath.Join(dir, "remarks.json"))
	if os.IsNotExist(err) {
		b = []byte(`{}`)
	} else if err != nil || !valid(b) {
		return fail(500)
	}
	r := response(b)
	if q.Method == "GET" {
		return r
	}
	if q.Method != "PUT" {
		return fail(405)
	}
	if q.Headers.Get("If-Match") != r.Headers.Get("ETag") {
		return fail(412)
	}
	if !valid(q.Body) {
		return fail(400)
	}
	if save(dir, q.Body) != nil {
		return fail(500)
	}
	return response(q.Body)
}

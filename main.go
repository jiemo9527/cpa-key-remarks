package main

/*
#include <stdlib.h>
#include <stdint.h>
typedef struct { void* ptr; size_t len; } Buffer;
typedef struct { uint32_t version; int (*call)(char*,uint8_t*,size_t,Buffer*); void (*release)(void*,size_t); void (*stop)(void); } API;
extern int invoke(char*,uint8_t*,size_t,Buffer*);
extern void releaseBuffer(void*,size_t);
extern void stopPlugin(void);
static inline void setup(API *p){p->version=1;p->call=invoke;p->release=releaseBuffer;p->stop=stopPlugin;}
*/
import "C"
import (
	_ "embed"
	"encoding/json"
	"net/http"
	"unsafe"
)

//go:embed index.html
var html []byte

func main() {}

//export cliproxy_plugin_init
func cliproxy_plugin_init(host unsafe.Pointer, p *C.API) C.int {
	if host == nil || p == nil {
		return 1
	}
	C.setup(p)
	return 0
}

//export releaseBuffer
func releaseBuffer(p unsafe.Pointer, n C.size_t) { C.free(p) }

//export stopPlugin
func stopPlugin() {}

//export invoke
func invoke(method *C.char, data *C.uint8_t, n C.size_t, out *C.Buffer) (rc C.int) {
	if out == nil {
		return 1
	}
	out.ptr = nil
	out.len = 0
	defer func() {
		if recover() != nil {
			rc = 1
		}
	}()
	if method == nil || n > 8<<20 || (n != 0 && data == nil) {
		return 1
	}
	result := dispatch(C.GoString(method), C.GoBytes(unsafe.Pointer(data), C.int(n)))
	b, err := json.Marshal(obj{"ok": true, "result": result})
	if err != nil || result == nil {
		return 1
	}
	out.ptr = C.CBytes(b)
	out.len = C.size_t(len(b))
	return 0
}

type obj = map[string]any

func dispatch(m string, b []byte) any {
	switch m {
	case "plugin.register", "plugin.reconfigure":
		return obj{"schema_version": 10, "metadata": obj{"Name": "Key Remarks", "Version": "0.1.0", "Author": "jiemo9527", "GitHubRepository": "https://github.com/jiemo9527/cpa-key-remarks"}, "capabilities": obj{"management_api": true}}
	case "management.register":
		return obj{"routes": []obj{{"Method": "GET", "Path": api}, {"Method": "PUT", "Path": api}}, "resources": []obj{{"Path": page, "Menu": "密钥备注", "Description": "保存和恢复客户端 Key 备注"}}}
	case "management.handle":
		var q request
		if json.Unmarshal(b, &q) != nil {
			return fail(400)
		}
		if q.Method == "GET" && q.Path == page {
			return reply{200, http.Header{"Content-Type": {"text/html; charset=utf-8"}, "Cache-Control": {"no-store"}, "Content-Security-Policy": {"default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'self'; base-uri 'none'; form-action 'none'"}}, html}
		}
		return serve("plugins/key-remarks", q)
	}
	return nil
}

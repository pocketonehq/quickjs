package libquickjs_test

import (
	"os/exec"
	"strings"
	"testing"

	lib "pocketone.dev/quickjs"
	"pocketone.dev/quickjs/libc"
)

// The copy runs JavaScript: numbers, strings, objects, regular expressions, dates, errors and garbage collection. The
// engine's own tests are upstream; PocketOne's ext/jsvm tests cover it in use.
func TestEval(t *testing.T) {
	tls := libc.NewTLS()
	defer tls.Close()
	rt := lib.XJS_NewRuntime(tls)
	defer lib.XJS_FreeRuntime(tls, rt)
	ctx := lib.XJS_NewContext(tls, rt)
	defer lib.XJS_FreeContext(tls, ctx)

	for _, c := range []struct{ js, want string }{
		{`1 + 2`, "3"},
		{`(0.1 + 0.2) + " " + (1e21) + " " + (-0) + " " + (0/0)`, "0.30000000000000004 1e+21 0 NaN"},
		{`JSON.stringify(JSON.parse('{"b":[1,2.5,null,true],"a":"\\u00e9\\ud83d\\ude00"}'))`, `{"b":[1,2.5,null,true],"a":"é😀"}`},
		{`"2026-12-23".replace(/(\d+)-(\d+)-(\d+)/, "$3/$2/$1")`, "23/12/2026"},
		{`new Date(0).toISOString()`, "1970-01-01T00:00:00.000Z"},
		{`typeof Date.now() + (Date.now() > 1.7e12)`, "numbertrue"},
		{`try { null.x } catch (e) { e.name }`, "TypeError"},
		{`(2n ** 100n).toString()`, "1267650600228229401496703205376"},
		{`Math.max(...Array.from({length: 1000}, (_, i) => i)) + Math.sqrt(2)`, "1000.4142135623731"},
		{`var n = 0; for (var i = 0; i < 1e5; i++) { var o = {i: i}; o.self = o; n += o.i % 7 } n`, "299995"},
		{`Object.keys({b: 1, a: 2, 1: 3}).join()`, "1,b,a"},
	} {
		if got := eval(t, tls, ctx, c.js); got != c.want {
			t.Errorf("%s\n got %s\nwant %s", c.js, got, c.want)
		}
	}
}

func eval(t *testing.T, tls *libc.TLS, ctx uintptr, js string) string {
	t.Helper()
	code, err := libc.CString(js)
	if err != nil {
		t.Fatal(err)
	}
	defer libc.Xfree(tls, code)
	file, err := libc.CString("test.js")
	if err != nil {
		t.Fatal(err)
	}
	defer libc.Xfree(tls, file)
	v := lib.XJS_Eval(tls, ctx, code, lib.Tsize_t(len(js)), file, lib.MJS_EVAL_TYPE_GLOBAL)
	p := lib.XJS_ToCStringLen2(tls, ctx, 0, v, 0)
	if p == 0 {
		t.Fatalf("%s: no result", js)
	}
	defer lib.XJS_FreeCString(tls, ctx, p)
	return libc.GoString(p)
}

// The point of the copy: a program that uses it gets no modernc.org/libc from it.
func TestNoSharedLibc(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Skip("no go command:", err)
	}
	for _, p := range strings.Fields(string(out)) {
		for _, m := range []string{"modernc.org/libc", "modernc.org/memory", "modernc.org/libquickjs"} {
			if p == m || strings.HasPrefix(p, m+"/") {
				t.Errorf("still imports %s", p)
			}
		}
	}
}

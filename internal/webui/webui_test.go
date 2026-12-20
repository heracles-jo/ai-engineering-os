package webui

import (
	"crypto/sha256"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
)

const inlineOne = `self.__next_f.push([1,"a\n</b>"])`
const inlineTwo = `(self.__next_f=self.__next_f||[]).push([0])`

func page(body string) string {
	return `<!DOCTYPE html><html><head><script src="/_next/static/chunks/a.js" async=""></script></head><body>` + body + `</body></html>`
}

func console(t *testing.T) *Handler {
	t.Helper()
	h, err := New(fstest.MapFS{
		".placeholder":              {Data: []byte("not served")},
		"index.html":                {Data: []byte(page(`<p>index</p><script>` + inlineTwo + `</script>`))},
		"workers.html":              {Data: []byte(page(`<p>workers</p><script>` + inlineOne + `</script><script id="x">` + inlineTwo + `</script><script>` + inlineOne + `</script>`))},
		"workers.txt":               {Data: []byte("1:payload")},
		"404.html":                  {Data: []byte(page(`<p>no such page</p>`))},
		"_not-found.html":           {Data: []byte(page(`<p>no such page</p>`))},
		"_next/static/chunks/a.js":  {Data: []byte("console.log(1)")},
		"_next/static/chunks/a.css": {Data: []byte("p{}")},
		"__next._tree.txt":          {Data: []byte("0:tree")},
		"settings/sync.html":        {Data: []byte(page(`<p>sync</p>`))},
		"odd.bin":                   {Data: []byte{0, 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func get(t *testing.T, h http.Handler, method, target string, header ...string) (*http.Response, string) {
	t.Helper()
	r := httptest.NewRequest(method, target, nil)
	for i := 0; i+1 < len(header); i += 2 {
		r.Header.Set(header[i], header[i+1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	res := w.Result()
	body, _ := io.ReadAll(res.Body)
	return res, string(body)
}

func hashOf(script string) string {
	sum := sha256.Sum256([]byte(script))
	return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
}

func TestAPathNamesAPageOrAFile(t *testing.T) {
	h := console(t)
	for _, c := range []struct {
		target, want, contentType string
	}{
		{"/", "<p>index</p>", "text/html; charset=utf-8"},
		{"/workers", "<p>workers</p>", "text/html; charset=utf-8"},
		{"/workers/", "<p>workers</p>", "text/html; charset=utf-8"},
		{"/workers?x=1", "<p>workers</p>", "text/html; charset=utf-8"},
		{"/settings/sync", "<p>sync</p>", "text/html; charset=utf-8"},
		{"/workers.txt", "1:payload", "text/plain; charset=utf-8"},
		{"/__next._tree.txt", "0:tree", "text/plain; charset=utf-8"},
		{"/_next/static/chunks/a.js", "console.log(1)", "text/javascript; charset=utf-8"},
		{"/_next/static/chunks/a.css", "p{}", "text/css; charset=utf-8"},
		{"/odd.bin", "\x00\x01", "application/octet-stream"},
	} {
		res, body := get(t, h, http.MethodGet, c.target)
		if res.StatusCode != http.StatusOK || !strings.Contains(body, c.want) {
			t.Errorf("GET %s = %d %q, want 200 with %q", c.target, res.StatusCode, body, c.want)
		}
		if got := res.Header.Get("Content-Type"); got != c.contentType {
			t.Errorf("GET %s: Content-Type %q, want %q", c.target, got, c.contentType)
		}
		if got := res.Header.Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("GET %s: X-Content-Type-Options %q", c.target, got)
		}
	}
}

func TestWhatIsNotThereIsNotFound(t *testing.T) {
	h := console(t)
	for _, target := range []string{
		"/nothing", "/workers/more", "/.placeholder", "/../webui.go", "/%2e%2e/%2e%2e/etc/passwd",
		"/workers/../../etc/passwd", "//workers", "/_next/static", "/_next/static/chunks", "/index", "/index/", "/404", "/404x", "/_not-found",
		"/index.html", "/404.html", "/workers.html", "/_not-found.html", "/settings/sync.html",
	} {
		res, body := get(t, h, http.MethodGet, target)
		if res.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", target, res.StatusCode)
		}
		if strings.Contains(body, "not served") || strings.Contains(body, "package webui") {
			t.Errorf("GET %s served a file it must not: %q", target, body)
		}
		if got := res.Header.Get("Cache-Control"); got != "no-store" {
			t.Errorf("GET %s: a 404 may be cached: %q", target, got)
		}
		if res.Header.Get("ETag") != "" {
			t.Errorf("GET %s: a 404 carries an ETag", target)
		}
	}
	// A page that is not there is answered with the console's own page.
	res, body := get(t, h, http.MethodGet, "/nothing")
	if !strings.Contains(body, "no such page") || res.Header.Get("Content-Security-Policy") == "" {
		t.Errorf("a missing page: %q, policy %q", body, res.Header.Get("Content-Security-Policy"))
	}
	// A file that is not there is not: a script would be read as a page.
	for _, target := range []string{"/_next/static/chunks/gone.js", "/gone.css", "/gone.txt"} {
		res, body := get(t, h, http.MethodGet, target)
		if res.StatusCode != http.StatusNotFound || strings.Contains(body, "<html") {
			t.Errorf("GET %s = %d %q, want a plain 404", target, res.StatusCode, body)
		}
		if got := res.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/plain") {
			t.Errorf("GET %s: Content-Type %q", target, got)
		}
	}
}

func TestAPageAllowsItsOwnInlineScriptsAndNoOthers(t *testing.T) {
	h := console(t)
	res, _ := get(t, h, http.MethodGet, "/workers")
	csp := res.Header.Get("Content-Security-Policy")
	for _, want := range []string{
		"default-src 'self'", "script-src 'self' " + hashOf(inlineOne) + " " + hashOf(inlineTwo) + ";",
		"style-src 'self';", "connect-src 'self'", "object-src 'none'", "base-uri 'none'", "form-action 'self'", "frame-ancestors 'none'",
	} {
		if !strings.Contains(csp, want) {
			t.Errorf("the policy of /workers lacks %q:\n%s", want, csp)
		}
	}
	for _, bad := range []string{"unsafe-inline", "unsafe-eval", "*", "http:", "https:"} {
		if strings.Contains(csp, bad) {
			t.Errorf("the policy holds %q:\n%s", bad, csp)
		}
	}
	if n := len(regexp.MustCompile(`'sha256-`).FindAllString(csp, -1)); n != 2 {
		t.Errorf("%d hashes, want 2 (a script that appears twice is allowed once):\n%s", n, csp)
	}
	// The index has one of the two scripts: it does not allow the other.
	res, _ = get(t, h, http.MethodGet, "/")
	index := res.Header.Get("Content-Security-Policy")
	if !strings.Contains(index, hashOf(inlineTwo)) || strings.Contains(index, hashOf(inlineOne)) {
		t.Errorf("the policy of / allows a script it does not have, or not its own:\n%s", index)
	}
	// A page without inline scripts allows none.
	res, _ = get(t, h, http.MethodGet, "/settings/sync")
	if got := res.Header.Get("Content-Security-Policy"); !strings.Contains(got, "script-src 'self';") {
		t.Errorf("the policy of a page without inline scripts:\n%s", got)
	}
	for _, name := range []string{"X-Frame-Options", "Referrer-Policy", "Cross-Origin-Opener-Policy"} {
		if res.Header.Get(name) == "" {
			t.Errorf("a page lacks %s", name)
		}
	}
	// What is not a page carries no policy of a page: it has its own,
	// which allows nothing (TestWhatIsNotAPageAllowsNothing).
	res, _ = get(t, h, http.MethodGet, "/_next/static/chunks/a.js")
	if strings.Contains(res.Header.Get("Content-Security-Policy"), "'self'") {
		t.Error("a script carries a page's policy")
	}
}

func TestTheHashIsOfWhatABrowserRuns(t *testing.T) {
	// A browser reads CR LF as LF before it runs a script, and hashes that.
	// What stands inside a script with a src is not run, and not allowed.
	got, err := scriptHashes([]byte("<html><body><script>a()\r\nb()</script><script type=\"application/json\">{\"x\":1}</script><script></script><SCRIPT SRC=\"/x.js\"></SCRIPT><script src=\"/y.js\">notRun()</script></body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	want := " " + hashOf("a()\nb()") + " " + hashOf(`{"x":1}`)
	if got != want {
		t.Fatalf("hashes %q, want %q", got, want)
	}
}

func TestWhatIsNotAPageAllowsNothing(t *testing.T) {
	h := console(t)
	for _, target := range []string{"/_next/static/chunks/a.js", "/_next/static/chunks/a.css", "/workers.txt"} {
		res, _ := get(t, h, http.MethodGet, target)
		if res.StatusCode != http.StatusOK {
			t.Fatalf("GET %s: %d", target, res.StatusCode)
		}
		if got, want := res.Header.Get("Content-Security-Policy"), "default-src 'none'; frame-ancestors 'none'"; got != want {
			t.Errorf("GET %s: policy %q, want %q", target, got, want)
		}
	}
}

func TestOnlyNamedFilesAreKeptForever(t *testing.T) {
	h := console(t)
	for target, want := range map[string]string{
		"/":                          "no-cache",
		"/workers":                   "no-cache",
		"/workers.txt":               "no-cache",
		"/__next._tree.txt":          "no-cache",
		"/_next/static/chunks/a.js":  "public, max-age=31536000, immutable",
		"/_next/static/chunks/a.css": "public, max-age=31536000, immutable",
	} {
		res, _ := get(t, h, http.MethodGet, target)
		if got := res.Header.Get("Cache-Control"); got != want {
			t.Errorf("GET %s: Cache-Control %q, want %q", target, got, want)
		}
	}
}

func TestAnUnchangedFileIsNotSentAgain(t *testing.T) {
	h := console(t)
	res, _ := get(t, h, http.MethodGet, "/workers")
	etag := res.Header.Get("ETag")
	if etag == "" {
		t.Fatal("no ETag")
	}
	res, body := get(t, h, http.MethodGet, "/workers", "If-None-Match", etag)
	if res.StatusCode != http.StatusNotModified || body != "" {
		t.Fatalf("with the ETag: %d %q", res.StatusCode, body)
	}
	if other, _ := get(t, h, http.MethodGet, "/"); other.Header.Get("ETag") == etag {
		t.Fatal("two pages share an ETag")
	}
}

func TestOnlyReadingIsAllowed(t *testing.T) {
	h := console(t)
	res, body := get(t, h, http.MethodHead, "/workers")
	if res.StatusCode != http.StatusOK || body != "" || res.Header.Get("Content-Length") == "" {
		t.Errorf("HEAD /workers = %d %q", res.StatusCode, body)
	}
	if res, body := get(t, h, http.MethodHead, "/nothing"); res.StatusCode != http.StatusNotFound || body != "" {
		t.Errorf("HEAD /nothing = %d %q", res.StatusCode, body)
	}
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch, http.MethodOptions} {
		res, _ := get(t, h, method, "/workers")
		if res.StatusCode != http.StatusMethodNotAllowed || res.Header.Get("Allow") != "GET, HEAD" {
			t.Errorf("%s /workers = %d, Allow %q", method, res.StatusCode, res.Header.Get("Allow"))
		}
	}
}

func TestABinaryWithoutAConsoleSaysSo(t *testing.T) {
	h, err := New(fstest.MapFS{".placeholder": {Data: []byte("x")}})
	if err != nil {
		t.Fatal(err)
	}
	if h.Built() {
		t.Fatal("a placeholder counts as a console")
	}
	res, body := get(t, h, http.MethodGet, "/")
	if res.StatusCode != http.StatusNotFound || !strings.Contains(body, "not part of this build") {
		t.Fatalf("GET / = %d %q", res.StatusCode, body)
	}
}

// The console this binary was built with, when it was built with one:
// every page's inline scripts are allowed by its policy.
func TestTheBuiltConsole(t *testing.T) {
	h, err := New(Files())
	if err != nil {
		t.Fatal(err)
	}
	if !h.Built() {
		t.Skip("this checkout has no console: run make web-dist")
	}
	// Found another way than the handler finds them, so that the two can
	// disagree: the build writes no ">" inside a script tag's attributes.
	script := regexp.MustCompile(`(?s)<script((?:\s[^>]*)?)>(.*?)</script>`)
	pages, scripts, forms := 0, 0, 0
	for _, name := range h.Paths() {
		if !strings.HasSuffix(name, ".html") {
			continue
		}
		pages++
		a := h.assets[name]
		for _, m := range script.FindAllSubmatch(a.body, -1) {
			if strings.Contains(string(m[1]), "src=") || len(m[2]) == 0 {
				continue
			}
			scripts++
			if !strings.Contains(a.csp, hashOf(string(m[2]))) {
				t.Errorf("%s: an inline script is not allowed by the page's policy: %.60q", name, m[2])
			}
		}
		if n := strings.Count(a.csp, "'sha256-"); n == 0 {
			t.Errorf("%s: the policy allows no inline script, and the build's pages start from some", name)
		}
		if strings.Contains(string(a.body), " style=\"") || strings.Contains(string(a.body), "<style") {
			t.Errorf("%s holds inline style, which the policy refuses", name)
		}
		// A form that the browser sends before the page's script has
		// taken it over goes as GET unless it says otherwise, with what
		// was typed (a passphrase) in the address.
		for _, form := range regexp.MustCompile(`(?i)<form\b[^>]*>`).FindAllString(string(a.body), -1) {
			forms++
			if !strings.Contains(strings.ToLower(form), `method="post"`) {
				t.Errorf("%s: a form would be sent with its fields in the address: %s", name, form)
			}
		}
	}
	if forms < 2 {
		t.Errorf("%d forms in the built pages, want those of sign-in and first setup at least", forms)
	}
	for _, want := range []string{"index.html", "404.html", "login.html", "setup.html", "overview.html", "workers.html"} {
		if h.assets[want] == nil {
			t.Errorf("the console lacks %s", want)
		}
	}
	if scripts == 0 {
		t.Error("no inline script was found in any page: this test looks for them the wrong way")
	}
	t.Logf("%d pages, %d inline scripts, %d forms, %d files", pages, scripts, forms, len(h.Paths()))
}

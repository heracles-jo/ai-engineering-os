// Package webui serves the console: the static export of web/ (Next.js),
// held in the binary (D26, ADR-021). There is no Node at run time and no
// server rendering: every page is a file made at build time, and what a
// page shows it reads from the API of the same origin.
//
// The handler knows the files it has and nothing else: a request names one
// of them or gets the not-found page. It reads no file system at request
// time, so a path cannot walk out of anything.
package webui

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"path"
	"sort"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// dist is web/out, copied here by `make web-dist`. In a checkout that has
// not built the console it holds the placeholder only.
//
//go:embed all:dist
var embedded embed.FS

// Files is the console this binary was built with.
func Files() fs.FS {
	sub, err := fs.Sub(embedded, "dist")
	if err != nil {
		panic(err) // the directory is named in the embed directive above
	}
	return sub
}

const (
	indexPage    = "index.html"
	notFoundPage = "404.html"
	// immutablePrefix is where the build puts files whose names carry a
	// hash of their content or the id of the build.
	immutablePrefix = "_next/static/"

	cacheImmutable  = "public, max-age=31536000, immutable"
	cacheRevalidate = "no-cache"
)

// policy is the Content-Security-Policy of a page, without its script
// hashes. Everything comes from this origin. The build puts the data a
// page starts from in inline scripts, so each page allows exactly the
// inline scripts it was built with, by hash, and no others.
const policy = "default-src 'self'; script-src 'self'%s; style-src 'self'; img-src 'self' data:; " +
	"font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

// filePolicy is the policy of everything that is not a page: nothing. A
// page uses a script or a style sheet under its own policy. This one is
// for a file opened as a document by its address: whatever is in it does
// not run.
const filePolicy = "default-src 'none'; frame-ancestors 'none'"

var contentTypes = map[string]string{
	".html":  "text/html; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".txt":   "text/plain; charset=utf-8",
	".json":  "application/json",
	".map":   "application/json",
	".svg":   "image/svg+xml",
	".png":   "image/png",
	".ico":   "image/x-icon",
	".woff2": "font/woff2",
}

type asset struct {
	body        []byte
	contentType string
	etag        string
	cache       string
	csp         string
	page        bool
}

// Handler serves the console.
type Handler struct {
	assets map[string]*asset
}

// New reads every file of the console into memory and works out, for each
// page, the policy that allows its inline scripts.
func New(files fs.FS) (*Handler, error) {
	h := &Handler{assets: map[string]*asset{}}
	err := fs.WalkDir(files, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		if strings.HasPrefix(name, ".") {
			return nil // the placeholder
		}
		body, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		ct, ok := contentTypes[path.Ext(name)]
		if !ok {
			ct = "application/octet-stream"
		}
		sum := sha256.Sum256(body)
		a := &asset{body: body, contentType: ct, etag: `"` + hex.EncodeToString(sum[:16]) + `"`, cache: cacheRevalidate, csp: filePolicy}
		if strings.HasPrefix(name, immutablePrefix) {
			a.cache = cacheImmutable
		}
		if path.Ext(name) == ".html" {
			hashes, err := scriptHashes(body)
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			a.csp = fmt.Sprintf(policy, hashes)
			a.page = true
		}
		h.assets[name] = a
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read the console: %w", err)
	}
	return h, nil
}

// Built reports whether there is a console to serve. A binary built
// without `make web-dist` has none.
func (h *Handler) Built() bool {
	return h.assets[indexPage] != nil
}

// scriptHashes returns " 'sha256-…'" for every inline script of a page, in
// the order of first appearance. A script with a src has no content to
// allow: it is allowed by where it comes from.
func scriptHashes(page []byte) (string, error) {
	z := html.NewTokenizer(bytes.NewReader(page))
	seen := map[string]bool{}
	var out []string
	for {
		switch z.Next() {
		case html.ErrorToken:
			if errors.Is(z.Err(), io.EOF) {
				return strings.Join(out, ""), nil
			}
			return "", z.Err()
		case html.StartTagToken:
			name, hasAttr := z.TagName()
			if string(name) != "script" {
				continue
			}
			external := false
			for hasAttr {
				var key []byte
				key, _, hasAttr = z.TagAttr()
				if string(key) == "src" {
					external = true
				}
			}
			if external {
				continue
			}
			// The tokenizer gives the content of a script as one text
			// token, with newlines as a browser reads them.
			if z.Next() != html.TextToken {
				continue // an empty script
			}
			sum := sha256.Sum256(z.Text())
			v := " 'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
			if !seen[v] {
				seen[v] = true
				out = append(out, v)
			}
		}
	}
}

// find returns the file a request path names: the file itself, the page
// of that name, or nothing.
func (h *Handler) find(p string) *asset {
	if !strings.HasPrefix(p, "/") {
		return nil
	}
	name := p[1:]
	if name == "" {
		return h.assets[indexPage]
	}
	// A page has one address, the one without ".html": the files of the
	// pages are not served under their own names (the index would have
	// two addresses, and the not-found page would be found).
	if path.Ext(name) == ".html" {
		return nil
	}
	if a := h.assets[name]; a != nil {
		return a
	}
	if path.Ext(name) != "" {
		return nil
	}
	name = strings.TrimSuffix(name, "/")
	// The index and the not-found page are not pages of their own names:
	// "/" is the one address of the index, and the not-found page is what
	// a missing page gets, with 404.
	if name == "index" || name == "404" || strings.HasPrefix(name, "_") {
		return nil
	}
	return h.assets[name+".html"]
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	header := w.Header()
	header.Set("X-Content-Type-Options", "nosniff")
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		header.Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	a := h.find(r.URL.Path)
	status := http.StatusOK
	if a == nil {
		status = http.StatusNotFound
		// A page that does not exist gets the console's not-found page. A
		// file that does not exist is not answered with a page: a script
		// or a style sheet would be read as one.
		if path.Ext(r.URL.Path) == "" {
			a = h.assets[notFoundPage]
		}
		if a == nil {
			header.Set("Cache-Control", "no-store")
			if !h.Built() {
				http.Error(w, "the console is not part of this build", status)
				return
			}
			http.Error(w, "not found", status)
			return
		}
	}
	header.Set("Content-Type", a.contentType)
	header.Set("Content-Security-Policy", a.csp)
	if a.page {
		header.Set("X-Frame-Options", "DENY")
		header.Set("Referrer-Policy", "no-referrer")
		header.Set("Cross-Origin-Opener-Policy", "same-origin")
	}
	if status != http.StatusOK {
		header.Set("Cache-Control", "no-store")
		w.WriteHeader(status)
		if r.Method == http.MethodGet {
			_, _ = w.Write(a.body)
		}
		return
	}
	header.Set("Cache-Control", a.cache)
	header.Set("ETag", a.etag)
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(a.body))
}

// Paths lists what the console holds, for tests and the startup log.
func (h *Handler) Paths() []string {
	out := make([]string, 0, len(h.assets))
	for name := range h.assets {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

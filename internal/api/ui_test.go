package api

import (
	"io"
	"io/fs"
	"net/http"
	"strings"
	"testing"
)

// uiStatus is the /ui/ status before (503) and after (200) the UI build.
func uiStatus() int {
	if _, err := fs.Stat(uiFS, "ui/dist/index.html"); err != nil {
		return http.StatusServiceUnavailable
	}
	return http.StatusOK
}

// TestUIServing checks the embedded UI: CSP on the document, no inline
// scripts or styles in it, and hashed assets under /ui/assets/.
func TestUIServing(t *testing.T) {
	s, _ := newServer(t)
	res := do(t, s, "GET", "/ui/", nil)
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if _, err := fs.Stat(uiFS, "ui/dist/index.html"); err != nil {
		if res.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("unbuilt UI: status %d, want 503", res.StatusCode)
		}
		t.Skip("UI not built (run npm run build in web/)")
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
	if got := res.Header.Get("Content-Security-Policy"); got != contentPolicy {
		t.Fatalf("CSP %q", got)
	}
	html := string(body)
	for _, bad := range []string{"<script>", "style=", "<style"} {
		if strings.Contains(html, bad) {
			t.Fatalf("index.html contains %q, which the CSP blocks", bad)
		}
	}
	i := strings.Index(html, `src="/ui/assets/`)
	if i < 0 {
		t.Fatal("no module script under /ui/assets/")
	}
	asset := html[i+len(`src="`):]
	asset = asset[:strings.IndexByte(asset, '"')]
	res = do(t, s, "GET", asset, nil)
	res.Body.Close()
	if res.StatusCode != http.StatusOK || !strings.Contains(res.Header.Get("Content-Type"), "javascript") {
		t.Fatalf("asset %s: %d %s", asset, res.StatusCode, res.Header.Get("Content-Type"))
	}
	res = do(t, s, "GET", "/ui/assets/../../server.go", nil)
	res.Body.Close()
	if res.StatusCode == http.StatusOK {
		t.Fatal("path traversal served a file")
	}
}

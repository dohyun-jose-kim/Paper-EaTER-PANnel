package api

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/chromedp/chromedp"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/lifecycle"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

const stoppedText = "we are currently working on batch input stability issue.\nthank you for your patience."

// recordUploads lists the import requests that the page sends from now on.
const recordUploads = `(() => {
  const send = window.fetch;
  window.uploads = [];
  window.fetch = (url, init) => {
    if (init?.method === "POST" && ["/api/papers", "/api/batch/open"].includes(url)) window.uploads.push(url);
    return send(url, init);
  };
  return true;
})()`

// onePagePDF builds a small valid PDF, so these tests need no local fixture.
func onePagePDF(text string) []byte {
	stream := "BT /F1 12 Tf 20 100 Td (" + text + ") Tj ET"
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	var offsets []int
	for i, body := range []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	} {
		offsets = append(offsets, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, body)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, o := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)
	return b.Bytes()
}

// selectionFiles writes a paper, a supplement, a renamed copy and a text file.
func selectionFiles(t *testing.T) map[string]string {
	t.Helper()
	dir, files := t.TempDir(), map[string]string{}
	for name, body := range map[string][]byte{
		"paper.pdf": onePagePDF("main paper"), "supplement.pdf": onePagePDF("supplement"),
		"renamed.pdf": onePagePDF("main paper"), "notes.txt": []byte("notes"),
	} {
		files[name] = filepath.Join(dir, name)
		if err := os.WriteFile(files[name], body, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return files
}

// profileWorkspace opens the product UI on an empty workspace with user profiles.
func profileWorkspace(t *testing.T) *e2e {
	t.Helper()
	ctx, done := browser(t)
	t.Cleanup(done)
	root := t.TempDir()
	db, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "app.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	ws, err := workspace.Open(t.Context(), db, root)
	if err != nil {
		t.Fatal(err)
	}
	root = filepath.Join(root, "papers")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	sched, err := scheduler.Open(db, scheduler.Config{Root: root, Workspace: ws})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sched.Close() })
	s, err := Start(Config{Root: root, Workspace: ws, Loop: &Loop{Scheduler: sched, TempDir: t.TempDir()}, Lifecycle: lifecycle.New(sched, nil)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	if err := chromedp.Do(ctx, chromedp.Navigate(s.URL()), chromedp.WaitVisible("section.panel input")); err != nil {
		t.Fatal(err)
	}
	return &e2e{t: t, ctx: ctx, s: s, sched: sched}
}

func (e *e2e) createProfile(name string) {
	e.t.Helper()
	if err := chromedp.Do(e.ctx, chromedp.SendKeys("section.panel input", name), chromedp.WaitEnabled("section.panel > button"), chromedp.Click("section.panel > button")); err != nil {
		e.t.Fatal(err)
	}
	e.wait("profile "+name, fmt.Sprintf(`document.querySelector(".profile-nav select")?.selectedOptions[0]?.text===%q && !document.querySelector("section.panel input")`, name))
}

// stopped checks the notice and that the page sent no import request.
func (e *e2e) stopped(what, want string) {
	e.t.Helper()
	e.wait(what+" stopped", fmt.Sprintf(`document.querySelector("main [role=alert]")?.innerText===%q`, want))
	if got := js[string](e, `JSON.stringify([window.uploads, !!document.querySelector("main [role=status]"), !!document.querySelector('main a[href="#/"]'), document.querySelector("input[type=file]").disabled, document.querySelector("input[type=file]").files.length])`); got != `[[],false,true,false,0]` {
		e.t.Fatalf("%s: uploads, processing status, Library link, picker disabled, files left = %s", what, got)
	}
}

func TestProfileImportStopsMultiplePDFs(t *testing.T) {
	e := profileWorkspace(t)
	e.createProfile("Fixture one")
	files := selectionFiles(t)
	e.goTo("#/import")
	e.wait("picker", `!!document.querySelector("input[type=file]")`)
	js[bool](e, recordUploads)
	js[bool](e, `(window.changes=0, document.addEventListener("change", () => window.changes++, true), true)`)

	// A batch that another tab opened must survive a stopped selection.
	held := &importBatch{ID: "held", owner: "another"}
	e.s.profile.batchMu.Lock()
	e.s.profile.batch = held
	e.s.profile.batchMu.Unlock()

	const unsupported = "Only a single PDF file can be imported. No file from this selection was imported."
	for i, tc := range []struct {
		what, want string
		names      []string
	}{
		{"paper and supplement", stoppedText, []string{"paper.pdf", "supplement.pdf"}},
		{"the same selection again", stoppedText, []string{"paper.pdf", "supplement.pdf"}},
		{"mixed selection", unsupported, []string{"paper.pdf", "notes.txt"}},
		{"renamed copies", stoppedText, []string{"paper.pdf", "renamed.pdf"}},
		{"unsupported file", unsupported, []string{"notes.txt"}},
	} {
		var paths []string
		for _, n := range tc.names {
			paths = append(paths, files[n])
		}
		if err := chromedp.Do(e.ctx, chromedp.SetUploadFiles("input[type=file]", paths)); err != nil {
			t.Fatal(err)
		}
		e.wait(tc.what+" reached the screen", fmt.Sprintf(`window.changes===%d`, i+1))
		e.stopped(tc.what, tc.want)
	}
	e.s.profile.batchMu.Lock()
	kept := e.s.profile.batch == held
	e.s.profile.batch = nil
	e.s.profile.batchMu.Unlock()
	if !kept {
		t.Fatal("a stopped selection replaced the open batch")
	}
	if left, err := os.ReadDir(e.s.cfg.Loop.TempDir); err != nil || len(left) != 0 {
		t.Fatalf("staging: %v %v", left, err)
	}
	var papers int
	if err := e.s.cfg.Workspace.DB.Reader().QueryRowContext(t.Context(), "SELECT (SELECT count(*) FROM catalog)+(SELECT count(*) FROM sources)").Scan(&papers); err != nil || papers != 0 {
		t.Fatalf("a stopped selection registered %d rows: %v", papers, err)
	}

	// Single files still pass, one import after the other.
	for i, name := range []string{"paper.pdf", "supplement.pdf"} {
		e.goTo("#/import")
		e.wait("picker", `!!document.querySelector("input[type=file]")`)
		if err := chromedp.Do(e.ctx, chromedp.SetUploadFiles("input[type=file]", []string{files[name]})); err != nil {
			t.Fatal(err)
		}
		e.wait("batch review", `document.querySelector("h1")?.textContent==="Batch Review" && !document.querySelector("main [role=alert]")`)
		js[bool](e, `(()=>{const s=document.querySelector("fieldset select");s.value="register";s.dispatchEvent(new Event("change",{bubbles:true}));return true})()`)
		e.wait("complete decisions", `[...document.querySelectorAll("button")].some(b=>b.textContent==="Register batch" && !b.disabled)`)
		e.click("button", "Register batch")
		e.wait("registered paper", fmt.Sprintf(`location.hash.includes("/paper/") && window.uploads.length===%d`, i+1))
	}
}

func TestImportDropStopsMultiplePDFs(t *testing.T) {
	ctx, done := browser(t)
	defer done()
	s := uiServer(t)
	open(t, ctx, s.URL())
	e := &e2e{t: t, ctx: ctx, s: s}
	e.goTo("#/import")
	e.wait("drop area", `!!document.querySelector(".drop")`)
	js[bool](e, recordUploads)
	drop := func(names string) {
		t.Helper()
		js[bool](e, fmt.Sprintf(`(() => {
  const data = new DataTransfer();
  for (const name of %s) data.items.add(new File([window.pdf ?? "content"], name));
  document.querySelector(".drop").dispatchEvent(new DragEvent("drop", {bubbles: true, cancelable: true, dataTransfer: data}));
  return true;
})()`, names))
	}
	drop(`["paper.pdf", "supplement.PDF"]`)
	e.stopped("two dropped PDFs", stoppedText)
	drop(`["paper.pdf", "notes.txt"]`)
	e.stopped("mixed drop", "Only a single PDF file can be imported. No file from this selection was imported.")
	if left, err := os.ReadDir(s.cfg.Root); err != nil || len(left) != 0 {
		t.Fatalf("stopped drop left files: %v %v", left, err)
	}
	for i, text := range []string{"first", "second"} {
		e.goTo("#/import")
		e.wait("drop area", `!!document.querySelector(".drop")`)
		js[bool](e, fmt.Sprintf(`(window.pdf=%q, true)`, onePagePDF(text)))
		drop(`["single.pdf"]`)
		e.wait("imported paper", fmt.Sprintf(`location.hash.includes("/paper/") && window.uploads.length===%d`, i+1))
	}
}

func TestFirstProfileSetup(t *testing.T) {
	e := profileWorkspace(t)
	if js[bool](e, `!!document.querySelector(".profile-nav") || [...document.querySelectorAll("button")].some(b=>/New profile|Close setup/.test(b.textContent))`) {
		t.Fatalf("first launch shows a control without effect: %s", e.text())
	}
	e.createProfile("Fixture one")
	onPicker := `document.activeElement===document.querySelector(".profile-nav select")`
	e.wait("focus on the new profile", onPicker)

	active := js[string](e, `document.querySelector(".profile-nav select").value`)
	toggle := func(label string, form bool) {
		t.Helper()
		// The keyboard operates the focused button, which must keep the focus.
		if err := chromedp.Do(e.ctx, chromedp.SendKeys(".profile-nav button", "\r")); err != nil {
			t.Fatal(err)
		}
		e.wait(label, fmt.Sprintf(`document.querySelector(".profile-nav button").textContent===%q && !!document.querySelector("section.panel input")===%t && document.activeElement===document.querySelector(".profile-nav button")`, label, form))
		if now := js[string](e, `document.querySelector(".profile-nav select").value`); now != active {
			t.Fatalf("setup switched the profile from %s to %s", active, now)
		}
	}
	toggle("Close setup", true)
	toggle("New profile", false)
	toggle("Close setup", true)
	e.createProfile("Fixture two")
	e.wait("focus on the second profile", onPicker)
}

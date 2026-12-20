// Command fakecli emulates the local wire formats using only frozen inputs.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
)

func main() {
	name := filepath.Base(os.Args[0])
	args := os.Args[1:]
	if len(args) == 0 {
		log.Fatal("missing command")
	}
	// Marker files beside the executable emulate a CLI change for tests:
	// fakecli.version replaces the reported version, fakecli.logout logs out,
	// fakecli.badmarkdown omits section 08 from the answer of a Markdown call.
	exe, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	marker := func(kind string) ([]byte, bool) {
		b, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "fakecli."+kind))
		return bytes.TrimSpace(b), err == nil
	}
	_, loggedOut := marker("logout")
	switch args[0] {
	case "--version":
		version := []byte("fakecli/v1")
		if v, ok := marker("version"); ok {
			version = v
		}
		fmt.Println(name, string(version))
		return
	case "login":
		if loggedOut {
			fmt.Println("Not logged in")
			return
		}
		fmt.Println("Logged in using ChatGPT")
		return
	case "auth":
		fmt.Printf(`{"loggedIn":%t,"email":"fixture@example.invalid","authMethod":"fixture"}`+"\n", !loggedOut)
		return
	case "usage":
		fmt.Println(`{"status":"SUCCESS"}`)
		return
	}
	if _, ok := marker("quota"); ok {
		fmt.Println(`{"type":"error","error":{"code":"quota_exhausted"}}`)
		os.Exit(1)
	}
	dir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "../../../plan.json"))
	if err != nil {
		log.Fatal(err)
	}
	var p scheduler.Plan
	if err = json.Unmarshal(b, &p); err != nil {
		log.Fatal(err)
	}
	id := filepath.Base(filepath.Dir(dir))
	slot := 0
	for _, c := range p.Calls {
		if c.ID != id {
			continue
		}
		for _, other := range p.Calls {
			if other.ID == id {
				break
			}
			if other.TaskKind == c.TaskKind && other.TaskRef == c.TaskRef {
				slot++
			}
		}
		// A shared binary also accepts the provider frozen in the approved call.
		if name == "fakecli" {
			name = string(c.Profile.CLI)
		}
		if c.Markdown() {
			if _, err := io.Copy(io.Discard, os.Stdin); err != nil {
				log.Fatal(err)
			}
			_, bad := marker("badmarkdown")
			text := markdown(p.PageCount, !bad)
			answer(name, args, []byte(text), map[string]string{"result": text})
			return
		}
		text, err := os.ReadFile("paper.txt")
		if err != nil {
			log.Fatal(err)
		}
		var pages []any
		for _, ref := range c.Evidence {
			_, part, ok := strings.Cut(string(text), fmt.Sprintf("\n=== page %d ===\n", ref.Page))
			if !ok {
				log.Fatal("missing page")
			}
			part, _, _ = strings.Cut(part, "\n=== page ")
			value := scenario(ref.Page, slot, part)
			elements := []any{}
			if ref.Page != 3 || slot != 2 {
				elements = append(elements, map[string]string{"type": "paragraph", "text": value})
			}
			pages = append(pages, map[string]any{"page": ref.Page, "elements": elements})
		}
		payload := map[string]any{"pages": pages, "page_count": len(pages), "title": "Fixture", "sections": []string{}, "figure_count": 0, "table_count": 0, "numbered_equation_count": 0}
		data, err := json.Marshal(payload)
		if err != nil {
			log.Fatal(err)
		}
		answer(name, args, data, map[string]any{"structured_output": payload})
		return
	}
	log.Fatal("unknown call")
}

// answer writes the final answer in the wire format of the named CLI.
func answer(name string, args []string, data []byte, claude any) {
	var err error
	switch name {
	case "claude":
		err = json.NewEncoder(os.Stdout).Encode(claude)
	case "agy":
		err = json.NewEncoder(os.Stdout).Encode(map[string]string{"response": string(data)})
	case "codex":
		i := slices.Index(args, "-o")
		if i < 0 || i+1 >= len(args) {
			log.Fatal("missing output path")
		}
		err = os.WriteFile(args[i+1], data, 0600)
		fmt.Println(`{"type":"turn.completed"}`)
	default:
		log.Fatal("expected claude, codex or agy basename")
	}
	if err != nil {
		log.Fatal(err)
	}
}

// LLM-Proposed: bounded source snippets, three distinct readings on page one,
// one near pair on page two, and missing coverage from voter three on page three.
func scenario(n, slot int, text string) string {
	runes := []rune(strings.TrimSpace(text))
	base := string(runes[:min(160, len(runes))])
	switch n {
	case 1:
		return fmt.Sprintf("Reading %d: %s", slot, base)
	case 2:
		if slot < 2 {
			return string([]rune(strings.Repeat(" "+base+" page transcription", 32))[:510]) + fmt.Sprint(slot)
		}
		return fmt.Sprintf("Alternative %d %s", slot, base)
	}
	return base
}

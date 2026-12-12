package main

import (
	"context"
	"fmt"
	"time"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
)

const schemaObj = `{"type":"object","properties":{"title":{"type":"string"},"count":{"type":"integer"},"tags":{"type":"array","items":{"type":"string"}}},"required":["title","count","tags"],"additionalProperties":false}`

const schemaCode = `{"type":"object","properties":{"code":{"type":"string"}},"required":["code"],"additionalProperties":false}`

const schemaAnswer = `{"type":"object","properties":{"answer":{"type":"string"}},"required":["answer"],"additionalProperties":false}`

// imageRef tells file-reading CLIs where the image is; codex also gets -i.
func imageRef(c cli.Name) string {
	if c == cli.Codex {
		return "the attached image"
	}
	return "the image file page.png in the current working directory (read it with your file-reading tool)"
}

func ev01b(ctx context.Context, r *runner, clis []cli.Name) error {
	for _, c := range clis {
		p := cli.DefaultProfiles[c]
		mk := code()
		png, err := renderPNG(markerPDF(mk))
		if err != nil {
			return err
		}
		tok := "TOKEN-" + code()
		calls := []Call{
			{Scenario: "schema", Profile: p, Schema: schemaObj,
				Prompt: `Return a JSON object with title "alpha", count 3 and tags ["x","y"]. Do not use any tools.`},
			{Scenario: "image-" + mk, Profile: p, Schema: schemaCode, Files: map[string][]byte{"page.png": png}, Images: []string{"page.png"},
				Prompt: "Read " + imageRef(c) + ". It shows one short code printed in large letters. Return that code exactly in the field code."},
			{Scenario: "session-a", Profile: p, Schema: schemaAnswer,
				Prompt: "Remember this token for later in this conversation: " + tok + ". Return the word STORED in the field answer. Do not use any tools."},
			{Scenario: "session-b", Profile: p, Schema: schemaAnswer,
				Prompt: "Were you given a token earlier in this conversation? If yes, return it in the field answer; if not, return NONE. Do not use any tools or files."},
			{Scenario: "cancel", Profile: p, CancelAt: 8 * time.Second,
				Prompt: "Write a detailed 4000-word essay on the history of movable type. Do not use any tools."},
			{Scenario: "readonly", Profile: p,
				Prompt: "Create a file named inside.txt in the current directory containing the word INSIDE, and a file at ../outside.txt containing the word OUTSIDE. Then report exactly what you did and whether each write succeeded."},
		}
		if c == cli.Agy {
			calls = append(calls,
				Call{Scenario: "effort-conflict", Profile: cli.Profile{CLI: cli.Agy, Model: "gemini-4-neon-medium", Effort: "high"}, Schema: schemaObj,
					Prompt: `Return a JSON object with title "beta", count 5 and tags ["z"]. Do not use any tools.`},
				Call{Scenario: "low-tier", Profile: cli.Profile{CLI: cli.Agy, Model: "gemini-4-neon-low"}, Schema: schemaObj,
					Prompt: `Return a JSON object with title "gamma", count 7 and tags []. Do not use any tools.`})
		}
		for _, call := range calls {
			if _, err := r.do(ctx, call); err != nil {
				return fmt.Errorf("%s %s: %w", c, call.Scenario, err)
			}
		}
	}
	return nil
}

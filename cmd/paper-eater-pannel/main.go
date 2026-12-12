// Command paper-eater-pannel starts the local backend and opens the UI in
// Chrome, with scheduler-backed lifecycle and an optional native launcher.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/api"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/lifecycle"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline/benchmark"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/sqlite"
)

func main() {
	root := flag.String("root", "", "paper root directory served read-only")
	browser := flag.String("browser", "chrome", "chrome: open Google Chrome; none: print the launch URL on stdout")
	launcher := flag.Bool("launcher", false, "print launcher credentials on stdout without opening a browser")
	fake := flag.Bool("dev-fake-run", false, "simulate a processing run (development only)")
	referenceFile := flag.String("benchmark-reference", "", "optional JSON reference transcripts by paper digest and page")
	flag.Parse()
	if *root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			log.Fatal(err)
		}
		*root = home
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sig)
	cfg := api.Config{Root: *root}
	var work lifecycle.Work
	if *fake {
		work = lifecycle.NewFakeRun(nil)
	} else {
		support, err := os.UserConfigDir()
		if err != nil {
			log.Fatal(err)
		}
		support = filepath.Join(support, "Paper-EaTER-PANnel")
		if err := os.MkdirAll(support, 0700); err != nil {
			log.Fatal(err)
		}
		db, err := sqlite.Open(context.Background(), filepath.Join(support, "app.sqlite"))
		if err != nil {
			log.Fatal(err)
		}
		defer db.Close()
		sched, err := scheduler.Open(db, scheduler.Config{Root: *root})
		if err != nil {
			log.Fatal(err)
		}
		defer func() {
			if err := sched.Close(); err != nil {
				log.Print(err)
			}
		}()
		var reference benchmark.Reference
		if *referenceFile != "" {
			data, err := os.ReadFile(*referenceFile)
			if err != nil {
				log.Fatal(err)
			}
			if err := json.Unmarshal(data, &reference); err != nil {
				log.Fatalf("benchmark reference: %v", err)
			}
		}
		cfg.Benchmark = func(ctx context.Context) ([]benchmark.Record, error) { return benchmark.Read(ctx, sched, reference) }
		cfg.Review = func(ctx context.Context, paper string) (pipeline.Snapshot, error) {
			return pipeline.Review(ctx, sched, paper)
		}
		work = sched
	}
	lc := lifecycle.New(work, nil)
	cfg.Lifecycle = lc
	s, err := api.Start(cfg)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("listening on %s", s.Origin())
	if *launcher {
		if err := json.NewEncoder(os.Stdout).Encode(map[string]string{"origin": s.Origin(), "token": s.Token()}); err != nil {
			log.Fatal(err)
		}
	} else {
		switch *browser {
		case "chrome":
			if err := exec.Command("open", "-a", "Google Chrome", s.URL()).Run(); err != nil {
				log.Printf("open Chrome failed: %v; open the launch URL manually", err)
			}
		case "none":
			fmt.Println(s.URL())
		default:
			log.Fatalf("unknown -browser %q", *browser)
		}
	}
	select {
	case <-sig:
		lc.Logout()
		<-lc.Done()
	case <-lc.Done():
	}
	if err := s.Close(); err != nil {
		log.Print(err)
	}
}

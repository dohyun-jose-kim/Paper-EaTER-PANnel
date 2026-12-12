// Command paper-eater-pannel starts the local backend and opens the UI in
// Chrome. This is the EV-06 packaging entry point; product features are not
// wired in yet.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/api"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/lifecycle"
)

func main() {
	root := flag.String("root", "", "paper root directory served read-only")
	browser := flag.String("browser", "chrome", "chrome: open Google Chrome; none: print the launch URL on stdout")
	launcher := flag.Bool("launcher", false, "print launcher credentials on stdout without opening a browser")
	fake := flag.Bool("dev-fake-run", false, "simulate a processing run (development only)")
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
	var work lifecycle.Work
	if *fake {
		work = lifecycle.NewFakeRun(nil)
	}
	lc := lifecycle.New(work, nil)
	cfg := api.Config{Root: *root}
	if *fake || *launcher {
		cfg.Lifecycle = lc
	}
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

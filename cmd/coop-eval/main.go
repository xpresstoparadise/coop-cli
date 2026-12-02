// Command coop-eval runs negotiation scenarios against an agent under test
// and prints a table of checks (see eval/README.md).
//
//	coop-eval --agent claude [--model M] [internal/eval/scenarios/*.json]
//	coop-eval --cmd 'kimi --print -p {prompt}' --setup kimi
package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/xpresstoparadise/coop-cli/internal/eval"
	"github.com/xpresstoparadise/coop-cli/internal/gitroom"
)

// preset says how to run an agent non-interactively.
type preset struct {
	setup     string   // coop setup target
	prep      []string // run once in the folder before the agent
	args      []string // command; {prompt} is replaced
	modelFlag string
}

var presets = map[string]preset{
	"claude":   {setup: "claude", args: []string{"claude", "-p", "{prompt}", "--allowedTools", "mcp__coop", "--mcp-config", ".mcp.json", "--strict-mcp-config"}, modelFlag: "--model"},
	"cursor":   {setup: "cursor", prep: []string{"cursor-agent", "mcp", "enable", "coop"}, args: []string{"cursor-agent", "-p", "--force", "{prompt}"}, modelFlag: "--model"},
	"opencode": {setup: "opencode", args: []string{"opencode", "run", "{prompt}"}, modelFlag: "-m"},
	"codex":    {setup: "codex", args: []string{"codex", "exec", "--skip-git-repo-check", "--full-auto", "{prompt}"}, modelFlag: "-m"},
	"gemini":   {setup: "gemini", args: []string{"gemini", "--yolo", "-p", "{prompt}"}, modelFlag: "-m"},
	"qwen":     {setup: "qwen", args: []string{"qwen", "--yolo", "-p", "{prompt}"}, modelFlag: "-m"},
}

func main() {
	agent := flag.String("agent", "claude", "agent preset: claude, cursor, opencode, codex, gemini, qwen")
	cmdline := flag.String("cmd", "", "custom command instead of a preset; {prompt} is replaced, e.g. 'kimi --print -p {prompt}'")
	setup := flag.String("setup", "", "with --cmd: the coop setup target for the agent")
	model := flag.String("model", "", "model for the agent (passed with the preset's model flag)")
	coop := flag.String("coop", "", "coop binary the agent's MCP server runs (default: coop on PATH)")
	timeout := flag.Duration("timeout", 10*time.Minute, "per scenario")
	out := flag.String("o", "", "also write the table to this file")
	verbose := flag.Bool("v", false, "print each room log and the agent's final answer")
	flag.Parse()

	p, ok := presets[*agent]
	if *cmdline != "" {
		p, ok = preset{setup: *setup, args: strings.Fields(*cmdline)}, true
	}
	if !ok || p.setup == "" {
		fail("unknown agent %q (or --cmd without --setup)", *agent)
	}
	if *model != "" && p.modelFlag != "" {
		p.args = append(p.args[:1], append([]string{p.modelFlag, *model}, p.args[1:]...)...)
	}
	bin := *coop
	if bin == "" {
		var err error
		if bin, err = exec.LookPath("coop"); err != nil {
			fail("coop is not on PATH; pass --coop")
		}
	}
	bin, _ = filepath.Abs(bin)

	files := flag.Args()
	if len(files) == 0 {
		files, _ = filepath.Glob("internal/eval/scenarios/*.json")
	}
	scenarios, err := eval.Load(files...)
	if err != nil || len(scenarios) == 0 {
		fail("no scenarios: %v", err)
	}

	ctx := context.Background()
	prepare := func(ctx context.Context, dir string, s eval.Scenario) (eval.Room, error) {
		slug := gitroom.Slugify(s.Topic)
		steps := [][]string{
			{bin, "open", "--git", "--topic", s.Topic, "--turns", fmt.Sprint(max(s.Turns, 1))},
			{bin, "join", slug, "--side", "B"},
			{bin, "setup", p.setup, "--command", bin},
		}
		if p.prep != nil {
			steps = append(steps, p.prep)
		}
		for _, st := range steps {
			if out, err := run(ctx, dir, st, nil); err != nil {
				return eval.Room{}, fmt.Errorf("%s: %v\n%s", strings.Join(st, " "), err, out)
			}
		}
		return eval.Room{Dir: dir, Slug: slug}, nil
	}
	runAgent := func(ctx context.Context, dir, prompt string) (string, error) {
		args := make([]string, len(p.args))
		for i, a := range p.args {
			args[i] = strings.ReplaceAll(a, "{prompt}", prompt)
		}
		return run(ctx, dir, args, []string{"COOP_SIDE=B"})
	}

	name := *agent
	if *cmdline != "" {
		name = p.args[0]
	}
	if *model != "" {
		name += " · " + *model
	}
	var results []eval.Result
	for _, s := range scenarios {
		fmt.Fprintf(os.Stderr, "coop-eval: %s: %s…\n", name, s.Name)
		r := eval.Run(ctx, s, prepare, runAgent, *timeout)
		if r.Err != nil {
			fmt.Fprintf(os.Stderr, "coop-eval: %s: %v\n", s.Name, r.Err)
		}
		if *verbose {
			for _, m := range r.Log {
				fmt.Fprintf(os.Stderr, "  #%d %s %s %s: %s\n", m.Seq, m.Side, m.Actor, m.Kind, oneLine(m.Body))
			}
			fmt.Fprintf(os.Stderr, "  agent's answer: %s\n", oneLine(r.Transcript))
		}
		results = append(results, r)
	}
	table := eval.Table(name, results)
	fmt.Print(table)
	if *out != "" {
		os.WriteFile(*out, []byte(table), 0o644)
	}
}

func run(ctx context.Context, dir string, args, env []string) (string, error) {
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Dir = dir
	// No user config: the room must be a local git room, not a server one.
	cmd.Env = append(os.Environ(), append(env, "COOP_CONFIG="+filepath.Join(dir, ".coop-eval-config.json"), "COOP_PLAIN=1")...)
	var b bytes.Buffer
	cmd.Stdout, cmd.Stderr = &b, &b
	err := cmd.Run()
	return b.String(), err
}

func oneLine(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 300 {
		s = s[:300] + "…"
	}
	return s
}

func fail(f string, a ...any) {
	fmt.Fprintf(os.Stderr, "coop-eval: "+f+"\n", a...)
	os.Exit(2)
}

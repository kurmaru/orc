package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"

	yaml "github.com/goccy/go-yaml"
)

type submodule struct {
	Dir string   `yaml:"dir"`
	Cmd []string `yaml:"commands"`
}

type configs struct {
	Workspace  string      `yaml:"workspace"`
	Submodules []submodule `yaml:"submodules"`
}

type state struct {
	cfg *configs
}

type commands map[string]func(*state, []string) error

func main() {
	if len(os.Args) < 2 {
		return
	}

	s := state{
		cfg: &configs{},
	}

	// Handle global flags, such as --help or --configs
	globalFlags := flag.NewFlagSet("global", flag.ExitOnError)
	cfgDir := globalFlags.String("configs", "./configs.yaml", "config file")
	if err := globalFlags.Parse(os.Args[1:]); err != nil {
		fmt.Printf("%v\n", err)
		return
	}

	data, err := os.ReadFile(*cfgDir)
	if err != nil {
		fmt.Printf("%v\n", err)
		return
	}

	if err := yaml.Unmarshal(data, s.cfg); err != nil {
		fmt.Printf("%v\n", err)
		return
	}

	// globalFlags.Args return non-arg string, which can be parse into command specific flags
	// This require the global flags used before the command, e.g. orc --configs=orches.yaml run
	args := globalFlags.Args()

	cmd := make(commands)
	cmd["run"] = run

	fn, ok := cmd[os.Args[1]]
	if !ok {
		return
	}

	if err := fn(&s, args); err != nil {
		fmt.Printf("%v\n", err)
	}
}

func run(s *state, args []string) error {
	for i := range len(s.cfg.Submodules) {
		if i == 0 {
			if err := stdCmd("tmux", "new-window", "-t", "69", "-n", s.cfg.Workspace); err != nil {
				return err
			}
		} else {
			if err := stdCmd("tmux", "split-window", "-h"); err != nil {
				return err
			}
		}
		if err := stdCmd("tmux", "select-layout", "main-horizontal"); err != nil {
			return err
		}
	}

	for i, cmd := range s.cfg.Submodules {
		target := fmt.Sprintf("%v.%v", s.cfg.Workspace, i+1)
		if err := stdCmd(
			"tmux",
			"send-keys",
			"-t", target,
			"cd ", cmd.Dir,
			"C-m",
		); err != nil {
			return nil
		}

		for _, c := range cmd.Cmd {
			if err := stdCmd(
				"tmux",
				"send-keys",
				"-t", target,
				c,
				"C-m",
			); err != nil {
				return err
			}
		}
	}

	return nil
}

func stdCmd(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

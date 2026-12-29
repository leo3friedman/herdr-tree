package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// version is when this was built, set by ./build.
var version = "0"

// on runs a command on another machine.
func on(machine string, command ...string) (string, error) {
	return onWith(machine, nil, command...)
}

func onWith(machine string, stdin []byte, command ...string) (string, error) {
	args := []string{"exec", "-i", "--on", machine, "--", "sh", "-c", `PATH="$HOME/.herdtree/bin:$PATH" exec "$@"`, "sh"}
	return hcFor("", stdin, append(args, command...)...)
}

// ownCommands are what a branch's parent's machine asks of its own machine.
var ownCommands = map[string]func(args []string) error{
	"_add":           add,
	"_save_terminal": saveTerminal,
	"_remove":        remove,
}

// ask runs one of those on a machine, which may be this one.
func ask(machine, command string, args ...string) error {
	if isHere(machine) {
		return ownCommands[command](args)
	}
	_, err := on(machine, append([]string{"herdtree", command}, args...)...)
	return err
}

func isHere(machine string) bool {
	tree, err := load()
	return err == nil && tree.Machine == machine
}

// address is what this machine calls a terminal on another one.
func address(machine, terminal string) string {
	if isHere(machine) {
		return terminal
	}
	return machine + "/" + terminal
}

func loadFrom(machine string) (*Tree, error) {
	if isHere(machine) {
		return load()
	}
	text, err := on(machine, "cat", ".herdtree/nodes.json")
	if err != nil {
		return nil, err
	}
	tree := &Tree{}
	return tree, json.Unmarshal([]byte(text), tree)
}

// copyTo installs herdtree on a machine that has no version of it, or an older one.
func copyTo(machine string) error {
	if isHere(machine) {
		return nil
	}
	theirs, _ := on(machine, "herdtree", "_version")
	if number(theirs) >= number(version) {
		return nil
	}
	builds, err := filepath.Glob(home("bin", "herdtree-*"))
	if err != nil {
		return err
	}
	for _, build := range builds {
		file, err := os.ReadFile(build)
		if err != nil {
			return err
		}
		const save = `mkdir -p ~/.herdtree/bin && cd ~/.herdtree/bin && cat >"$1.new" && chmod +x "$1.new" && mv "$1.new" "$1"`
		if _, err := onWith(machine, file, "sh", "-c", save, "sh", filepath.Base(build)); err != nil {
			return err
		}
	}
	_, err = on(machine, "sh", "-c", `cd ~/.herdtree/bin && ln -sf "herdtree-$(uname -s)-$(uname -m)" herdtree`)
	return err
}

func number(version string) int {
	number, _ := strconv.Atoi(strings.TrimSpace(version))
	return number
}

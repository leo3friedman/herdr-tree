package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const timeout = 30 * time.Second

// hcError is an error that `hc` explains, such as "not_found".
type hcError struct{ Kind, Message string }

func (e hcError) Error() string { return e.Message }

func hc(args ...string) (string, error) {
	return hcFor("", args...)
}

// hcFor runs hc on behalf of a terminal. If that starts another one, it becomes its parent and gets alerts about it.
func hcFor(terminal string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	var out, errOut bytes.Buffer
	command := exec.CommandContext(ctx, "hc", args...)
	command.Env = append(os.Environ(), "HC_TERMINAL_ID="+terminal)
	command.Stdout, command.Stderr = &out, &errOut
	err := command.Run()
	if ctx.Err() != nil {
		return "", errors.New("no answer from hc after " + timeout.String())
	}
	if failed := (*exec.ExitError)(nil); errors.As(err, &failed) {
		var answer struct{ Error hcError }
		if json.Unmarshal(errOut.Bytes(), &answer) == nil {
			return "", answer.Error
		}
		return "", errors.New(strings.TrimPrefix(strings.TrimSpace(errOut.String()), "herdtree: "))
	}
	return out.String(), err
}

type Terminal struct {
	Address string
	State   string
	Status  struct{ State string }
	Turn    int
	Labels  map[string]string
	Parent  string
}

// terminalOf returns a node's terminal, or nil if it has ended.
func terminalOf(node *Node) (*Terminal, error) {
	if node == nil || node.Terminal == "" {
		return nil, nil
	}
	found, err := getTerminal(node.Terminal)
	if kind := (hcError{}); errors.As(err, &kind) && kind.Kind == "not_found" {
		return nil, nil
	}
	if err != nil || found.State != "live" {
		return nil, err
	}
	return found, nil
}

func getTerminal(address string) (*Terminal, error) {
	text, err := hc("get", address)
	if err != nil {
		return nil, err
	}
	found := &Terminal{}
	return found, json.Unmarshal([]byte(text), found)
}

// hasAgent is false if the agent has ended and its terminal is still there.
func (terminal *Terminal) hasAgent() bool {
	return terminal.Labels["herdtree.agent"] != ""
}

func (branch *Branch) status() string {
	terminal, err := terminalOf(branch.Node)
	if err != nil {
		return "unknown"
	}
	if terminal == nil || !terminal.hasAgent() {
		return "stopped"
	}
	switch terminal.Status.State {
	case "working", "blocked":
		return terminal.Status.State
	case "error":
		return "blocked"
	}
	// Herdr notes the last turn you looked at.
	if seen, _ := strconv.Atoi(terminal.Labels["herdr.seen"]); terminal.Turn > seen {
		return "done"
	}
	return "idle"
}

package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func open(args []string) error {
	branch, _, err := findToChange(parse(flagSet("open"), args, "a node")[0])
	if err != nil {
		return err
	}
	terminal, err := start(branch.ID, "")
	if err != nil {
		return err
	}
	fmt.Println(terminal)
	return nil
}

// start gets a branch running if it isn't, and returns its terminal.
func start(id, request string) (string, error) {
	unlock, err := lock(home("memory")) // one at a time, so a branch never gets two agents
	if err != nil {
		return "", err
	}
	defer unlock()
	tree, err := load()
	if err != nil {
		return "", err
	}
	node := tree.Nodes[id]
	terminal, err := terminalOf(node)
	if err != nil {
		return "", err
	}
	if terminal != nil && !terminal.hasAgent() {
		return node.Terminal, bringBack(node.Terminal)
	}
	if terminal != nil {
		return node.Terminal, nil
	}

	run := []string{"run", "--json", "--bg", "--outlive-parent", "--cwd", node.Folder,
		"--label", "herdr.space=herdtree", "--label", "herdr.tab=" + id, "--label", "herdtree.agent=running"}
	parentTerminal := ""
	if node.Parent != nil {
		above, err := terminalOf(tree.Nodes[node.Parent.ID])
		if err != nil {
			return "", err
		}
		if above != nil {
			parentTerminal = above.Address
		}
	}
	if parentTerminal == "" {
		run = append(run, "--no-parent")
	}
	herdtree, err := os.Executable()
	if err != nil {
		return "", err
	}
	text, err := hcFor(parentTerminal, append(run, "--", herdtree, "_run", id, request)...)
	if err != nil {
		return "", err
	}
	var started Terminal
	if err := json.Unmarshal([]byte(text), &started); err != nil {
		return "", err
	}
	return started.Address, change(func(tree *Tree) error {
		tree.Nodes[id].Terminal = started.Address
		return nil
	})
}

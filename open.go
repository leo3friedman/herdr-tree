package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

func open(args []string) error {
	id := parse(flagSet("open"), args, "a node")[0]
	branch, parent, err := findToChange(id)
	if err != nil {
		return err
	}
	var terminal string
	if isHere(parent.Machine) {
		if err := copyTo(branch.Machine); err != nil {
			return err
		}
		terminal, err = start(branch.Child, parent.ID, "")
	} else {
		if err := copyTo(parent.Machine); err != nil {
			return err
		}
		terminal, err = on(parent.Machine, "herdtree", "open", id)
		terminal = strings.TrimSpace(terminal[strings.LastIndex(terminal, "/")+1:])
	}
	if err != nil {
		return err
	}
	fmt.Println(address(branch.Machine, terminal))
	return nil
}

// start gets a branch running if it isn't, and returns its terminal as its own machine calls it.
func start(branch Child, parent, request string) (string, error) {
	unlock, err := lock(home("memory")) // one at a time, so a branch never gets two agents
	if err != nil {
		return "", err
	}
	defer unlock()
	tree, err := loadFrom(branch.Machine)
	if err != nil {
		return "", err
	}
	node := tree.Nodes[branch.ID]
	if node == nil {
		return "", fmt.Errorf("%s has no record of it; delete it and add a new one", branch.Machine)
	}
	terminal, err := terminalOf(branch.Machine, node)
	if err != nil {
		return "", err
	}
	if terminal != nil {
		return node.Terminal, nil
	}

	here, err := load()
	if err != nil {
		return "", err
	}
	run := []string{"run", "--json", "--bg", "--outlive-parent", "--cwd", node.Folder,
		"--label", "herdr.space=herdtree", "--label", "herdr.tab=" + branch.ID}
	if !isHere(branch.Machine) {
		run = append(run, "--on", branch.Machine)
	}
	above, err := terminalOf(here.Machine, here.Nodes[parent])
	if err != nil {
		return "", err
	}
	parentTerminal := ""
	if above != nil {
		parentTerminal = above.Address
	} else {
		run = append(run, "--no-parent")
	}
	run = append(run, "--", "sh", "-c", `exec ~/.herdtree/bin/herdtree _run "$@"`, "sh", branch.ID, request)
	text, err := hcFor(parentTerminal, nil, run...)
	if err != nil {
		return "", err
	}
	var started Terminal
	if err := json.Unmarshal([]byte(text), &started); err != nil {
		return "", err
	}
	id := started.Address[strings.LastIndex(started.Address, "/")+1:]
	return id, ask(branch.Machine, "_save_terminal", branch.ID, id)
}

func saveTerminal(args []string) error {
	return change(func(tree *Tree) error {
		if node := tree.Nodes[args[0]]; node != nil {
			node.Terminal = args[1]
		}
		return nil
	})
}

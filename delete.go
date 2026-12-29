package main

import (
	"errors"
	"fmt"
)

func deleteBranch(args []string) error {
	flags := flagSet("delete")
	force := flags.Bool("force", false, "")
	id := parse(flags, args, "a node")[0]
	branch, parent, err := findToChange(id)
	if err != nil {
		return err
	}
	if !isHere(parent.Machine) {
		return fmt.Errorf("its parent is on %s; delete it there", parent.Machine)
	}
	if !*force {
		unlock, err := lock(home("memory")) // so it isn't being started
		if err != nil {
			return err
		}
		defer unlock()
		if err := ask(branch.Machine, "_remove", id); err != nil {
			return err
		}
	}
	return removeFromParent(parent.ID, id)
}

// remove ends a branch's session and drops its node.
func remove(args []string) error {
	return change(func(tree *Tree) error {
		node := tree.Nodes[args[0]]
		if node == nil {
			return nil
		}
		if len(node.Children) > 0 {
			return errors.New("it has children; delete them first, or use --force to drop them all from the tree")
		}
		terminal, err := terminalOf(tree.Machine, node)
		if err != nil {
			return err
		}
		if terminal != nil {
			if _, err := hc("kill", node.Terminal); err != nil {
				return err
			}
		}
		delete(tree.Nodes, args[0])
		return nil
	})
}

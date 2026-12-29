package main

import (
	"errors"
	"slices"
)

func deleteBranch(args []string) error {
	flags := flagSet("delete")
	force := flags.Bool("force", false, "")
	id := parse(flags, args, "a node")[0]
	branch, parent, err := findToChange(id)
	if err != nil {
		return err
	}
	if len(branch.Node.Children) > 0 && !*force {
		return errors.New("it has children; delete them first, or use --force to drop them all from the tree")
	}
	unlock, err := lock(home("memory")) // so it isn't being started
	if err != nil {
		return err
	}
	defer unlock()
	return change(func(tree *Tree) error {
		if !*force {
			terminal, err := terminalOf(tree.Nodes[id])
			if err != nil {
				return err
			}
			if terminal != nil {
				if _, err := hc("kill", terminal.Address); err != nil {
					return err
				}
			}
			delete(tree.Nodes, id)
		}
		siblings, err := tree.siblings(parent)
		if err != nil {
			return err
		}
		*siblings = slices.DeleteFunc(*siblings, func(child Child) bool { return child.ID == id })
		return nil
	})
}

package main

import (
	"fmt"
	"slices"
	"strings"
)

// Branch is a node's place in the tree.
type Branch struct {
	Child
	Node      *Node // nil if there is no record of it, or it can't be reached
	Above     *Branch
	Last      bool // of its siblings
	Reachable bool
}

// walk finds every branch, from the top down.
func walk() ([]*Branch, error) {
	here, err := load()
	if err != nil {
		return nil, err
	}
	trees := map[string]*Tree{here.Machine: here} // nil if a machine can't be reached
	var found []*Branch
	var add func(children []Child, above *Branch)
	add = func(children []Child, above *Branch) {
		for i, child := range children {
			tree, known := trees[child.Machine]
			if !known {
				tree, _ = loadFrom(child.Machine)
				trees[child.Machine] = tree
			}
			branch := &Branch{Child: child, Above: above, Last: i == len(children)-1, Reachable: tree != nil}
			found = append(found, branch)
			if tree != nil && tree.Nodes[child.ID] != nil {
				branch.Node = tree.Nodes[child.ID]
				add(branch.Node.Children, branch)
			}
		}
	}
	add(here.roots(), nil)
	return found, nil
}

// roots are the top branches. Only your computer has those. On other machines, it's the ones whose parent is elsewhere.
func (tree *Tree) roots() []Child {
	if len(tree.Top) > 0 {
		return tree.Top
	}
	var roots []Child
	for id, node := range tree.Nodes {
		if node.Parent != nil && node.Parent.Machine != tree.Machine {
			roots = append(roots, Child{ID: id, Title: node.Title, Machine: tree.Machine})
		}
	}
	slices.SortFunc(roots, func(a, b Child) int { return strings.Compare(a.ID, b.ID) }) // maps have no order
	return roots
}

func find(id string) (*Branch, error) {
	branches, err := walk()
	if err != nil {
		return nil, err
	}
	for _, branch := range branches {
		if branch.ID == id {
			return branch, nil
		}
	}
	return nil, fmt.Errorf("there is no branch %s; see `herdtree list`", id)
}

// findToChange also returns the parent, which has no ID above a top branch. It fails if the caller may not change it.
func findToChange(id string) (*Branch, Parent, error) {
	branch, err := find(id)
	if err != nil {
		return nil, Parent{}, err
	}
	here, err := load()
	if err != nil {
		return nil, Parent{}, err
	}
	parent := Parent{Machine: here.Machine}
	if branch.Above != nil {
		parent = Parent{ID: branch.Above.ID, Machine: branch.Above.Machine}
	} else if branch.Node != nil && branch.Node.Parent != nil {
		parent = *branch.Node.Parent
	}
	if caller() != "" && caller() != parent.ID {
		return nil, Parent{}, fmt.Errorf("agents can only open and delete their direct children")
	}
	return branch, parent, nil
}

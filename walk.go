package main

import "fmt"

// Branch is a node's place in the tree.
type Branch struct {
	Child
	Node  *Node
	Above *Branch
	Last  bool // of its siblings
}

// walk finds every branch, from the top down.
func walk() ([]*Branch, error) {
	tree, err := load()
	if err != nil {
		return nil, err
	}
	var found []*Branch
	var add func(children []Child, above *Branch)
	add = func(children []Child, above *Branch) {
		for i, child := range children {
			branch := &Branch{Child: child, Node: tree.Nodes[child.ID], Above: above, Last: i == len(children)-1}
			found = append(found, branch)
			add(branch.Node.Children, branch)
		}
	}
	add(tree.Top, nil)
	return found, nil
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

// findToChange also returns the parent's ID, which is "" for a top branch. It fails if the caller may not change it.
func findToChange(id string) (branch *Branch, parent string, err error) {
	branch, err = find(id)
	if err != nil {
		return nil, "", err
	}
	if branch.Above != nil {
		parent = branch.Above.ID
	}
	if caller() != "" && caller() != parent {
		return nil, "", fmt.Errorf("agents can only open and delete their direct children")
	}
	return branch, parent, nil
}

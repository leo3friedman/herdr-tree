package main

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

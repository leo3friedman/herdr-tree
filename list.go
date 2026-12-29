package main

import (
	"fmt"
	"os"
	"text/tabwriter"
)

func list(args []string) error {
	parse(flagSet("list"), args)
	branches, err := walk()
	if err != nil {
		return err
	}
	table := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	for _, branch := range branches {
		fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", branch.lines()+branch.Title, branch.Machine, branch.ID, branch.status())
	}
	return table.Flush()
}

// lines are what connects a branch to its parent.
func (branch *Branch) lines() string {
	if branch.Above == nil {
		return ""
	}
	lines := "├─ "
	if branch.Last {
		lines = "└─ "
	}
	for above := branch.Above; above.Above != nil; above = above.Above {
		if above.Last {
			lines = "   " + lines
		} else {
			lines = "│  " + lines
		}
	}
	return lines
}

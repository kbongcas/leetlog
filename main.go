package main

import (
	"fmt"
	"os"

	"kbongcas/leetlog/commands"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		return
	}

	switch os.Args[1] {
	case "add":
		commands.HandleAdd(os.Args[2])
	default:
		usage()
	}
}

func usage() {
	fmt.Print(`leetlog - track your LeetCode progress in Markdown
Usage:
  leetlog add <leetcode_slug>
		- leetcode_sluc can be found through the url
		- https://leetcode.com/problems/two-sum/description/
		- slug = two-sum

Examples:
  leetlog add two-sum
`)
}

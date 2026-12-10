package adventofcode

import (
	"fmt"
	"slices"
)

var Entries = make([]Entry, 0)

func runEntries(entries []Entry, parts ...Part) {
	for _, entry := range entries {
		for part := range entry.Cases {
			if !slices.Contains(parts, part) {
				continue
			}

			entry.Test(part)
		}
	}
}

func ParseArgs(args []string) {
	// fmt.Printf("Args: %v\n", args)
	// fmt.Printf("Entries: %v\n", Entries)
	// fmt.Printf("Entry: %v\n", Entries[0].Test(P1))

	var solveFlag = slices.Index(args, "--solve")
	var solve = solveFlag > -1
	if solve {
		if solveFlag == 0 {
			args = args[1:]
		} else {
			args = append(args[:solveFlag], args[solveFlag+1:]...)
		}
	}

	if len(args) == 0 {
		return
	}

	var head = args[0]
	var flags = []string{
		"advent",
		"advent-of-code",
		"adventofcode",
		"advent-code",
		"adventcode",
	}

	if !slices.Contains(flags, head) {
		return
	}

	args = args[1:]

	if len(args) == 0 {
		runEntries(Entries)
		return
	}

	for _, entry := range Entries {
		fmt.Printf("Entry %s:\n", entry.Name)

		if args[0] != entry.Name {
			continue
		}

		// Consume the entry name/part
		args = args[1:]

		var parts = make([]Part, 0)

		if len(args) == 0 {
			goto execute
		}

		switch args[0] {
		case "p1", "--p1":
			parts = append(parts, P1)
		case "p2", "--p2":
			parts = append(parts, P2)
		}

	execute:
		if len(parts) == 0 {
			for part := range entry.Cases {
				parts = append(parts, part)
			}
		}

		for _, part := range parts {
			if solve {
				entry.Solve(part)
			} else {
				entry.Test(part)
			}
		}
	}
}

# Advent of Code 2026 in Go

Each day has its own Go file, from `day01.go` through `day12.go`. Implement the two part functions in that day's file. Each function receives the full input as a string and returns an answer string and an error.

Save your Day 1 puzzle input as `inputs/day01.txt` and run the part you want to solve.

```sh
go run . -day 1 -part 1
go run . -day 1 -part 2
```

Use `-input` to try a different file.

```sh
go run . -day 1 -part 1 -input inputs/example.txt
```

Git ignores `inputs/*.txt`.

## Day 6 visualization

With Graphviz installed, run `go run . -day 6 -svg day06.svg` to draw the wires and highlight the center light in gold. Omit `-svg` to print the answer without Graphviz.

Run `go run . -day 6 -part 2 -svg day06-part2.svg` for the oriented grid. Reference lights are green and light 2026 is gold. X increases to the right and Y increases downward.

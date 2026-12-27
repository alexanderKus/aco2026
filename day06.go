package main

import (
	"flag"
	"fmt"
	"image"
	"math"
	"os/exec"
	"slices"
	"strconv"
	"strings"
)

var day06SVG = flag.String("svg", "", "write Day 6 grid to this SVG file using Graphviz")

type lightGraph map[int]map[int]bool

func parseLights(input string) (lightGraph, error) {
	g := make(lightGraph)
	for _, line := range strings.Fields(input) {
		left, right, ok := strings.Cut(line, "-")
		a, err := strconv.Atoi(left)
		if !ok || err != nil {
			return nil, fmt.Errorf("invalid connection %q", line)
		}
		for _, id := range strings.Split(right, ",") {
			b, err := strconv.Atoi(id)
			if err != nil || a == b {
				return nil, fmt.Errorf("invalid connection %q", line)
			}
			if g[a] == nil {
				g[a] = make(map[int]bool)
			}
			if g[b] == nil {
				g[b] = make(map[int]bool)
			}
			g[a][b], g[b][a] = true, true
		}
	}
	return g, nil
}

func (g lightGraph) distances(start int) map[int]int {
	dist := map[int]int{start: 0}
	queue := []int{start}
	for i := 0; i < len(queue); i++ {
		a := queue[i]
		for b := range g[a] {
			if _, visited := dist[b]; !visited {
				dist[b] = dist[a] + 1
				queue = append(queue, b)
			}
		}
	}
	return dist
}

func day06Part1(input string) (string, error) {
	return solveLights(input, *day06SVG)
}

func solveLights(input, svgPath string) (string, error) {
	g, err := parseLights(input)
	if err != nil {
		return "", err
	}
	grid, side, err := g.layout()
	if err != nil {
		return "", err
	}
	center := grid[len(grid)/2]
	if svgPath != "" {
		if err := g.renderSVG(grid, side, center, nil, svgPath); err != nil {
			return "", err
		}
	}
	return strconv.Itoa(center), nil
}

func (g lightGraph) layout() ([]int, int, error) {
	side := int(math.Sqrt(float64(len(g))))
	var corners []int
	for id, neighbors := range g {
		if len(neighbors) == 2 {
			corners = append(corners, id)
		}
	}
	if side*side != len(g) || side%2 == 0 || len(corners) != 4 {
		return nil, 0, fmt.Errorf("expected an odd square grid with four corners")
	}

	// Choose two corners on the same edge as the top left and top right.
	slices.Sort(corners)
	left := g.distances(corners[0])
	var right map[int]int
	for _, id := range corners[1:] {
		if left[id] == side-1 {
			right = g.distances(id)
			break
		}
	}
	if right == nil || len(left) != len(g) {
		return nil, 0, fmt.Errorf("cannot locate adjacent corners")
	}

	// Distances from these corners are x+y and (side-1-x)+y.
	grid := make([]int, len(g))
	occupied := make([]bool, len(g))
	for id, d := range left {
		x := (d - right[id] + side - 1) / 2
		y := d - x
		if x < 0 || x >= side || y < 0 || y >= side || occupied[y*side+x] {
			return nil, 0, fmt.Errorf("invalid grid position for light %d", id)
		}
		grid[y*side+x] = id
		occupied[y*side+x] = true
	}
	return grid, side, nil
}

func (g lightGraph) renderSVG(grid []int, side, target int, coords map[int]image.Point, svgPath string) error {
	var dot strings.Builder
	dot.WriteString(`graph lights {
  graph [bgcolor="#102235" pad=0.35]
  node [shape=circle style=filled fontname="Helvetica" fillcolor="#dcf4ff" color="#71c7ed" width=0.6]
  edge [color="#79abc5" penwidth=2]
`)
	const step = 90
	if coords != nil {
		origin := coords[grid[0]]
		for _, p := range coords {
			origin.X = min(origin.X, p.X)
			origin.Y = min(origin.Y, p.Y)
		}
		for i := 0; i < side; i++ {
			fmt.Fprintf(&dot, "  x%d [shape=plaintext style=solid fontcolor=white label=\"x=%d\" pos=\"%d,%d!\"]\n", i, origin.X+i, (origin.X+i)*step, (1-origin.Y)*step)
			fmt.Fprintf(&dot, "  y%d [shape=plaintext style=solid fontcolor=white label=\"y=%d\" pos=\"%d,%d!\"]\n", i, origin.Y+i, (origin.X-1)*step, -(origin.Y+i)*step)
		}
	}
	for i, id := range grid {
		p := image.Pt(i%side, i/side)
		if coords != nil {
			p = coords[id]
		}
		style := ""
		if id == target {
			style = ` fillcolor="#ffc857" color="#fff1bc" penwidth=3`
		} else if coords != nil && id >= 1 && id <= 3 {
			style = ` fillcolor="#54e89b" color="#b4ffd6" penwidth=3`
		}
		if coords != nil && style != "" {
			style += fmt.Sprintf(` label="%d\n(%d,%d)" fontsize=12`, id, p.X, p.Y)
		}
		fmt.Fprintf(&dot, "  %d [pos=\"%d,%d!\"%s]\n", id, p.X*step, -p.Y*step, style)
		for other := range g[id] {
			if id < other {
				fmt.Fprintf(&dot, "  %d -- %d\n", id, other)
			}
		}
	}
	dot.WriteString("}\n")
	cmd := exec.Command("neato", "-n2", "-Tsvg", "-o", svgPath)
	cmd.Stdin = strings.NewReader(dot.String())
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("render grid with Graphviz: %w %s", err, output)
	}
	return nil
}

func day06Part2(input string) (string, error) {
	anchors := [3]image.Point{{47, 30}, {29, 59}, {56, 35}}
	return lightCoordinates(input, anchors, 2026)
}

func lightCoordinates(input string, anchors [3]image.Point, target int) (string, error) {
	g, err := parseLights(input)
	if err != nil {
		return "", err
	}
	grid, side, err := g.layout()
	if err != nil {
		return "", err
	}
	pos := make(map[int]image.Point, len(grid))
	for i, id := range grid {
		pos[id] = image.Pt(i%side, i/side)
	}
	for _, id := range []int{1, 2, 3, target} {
		if _, ok := pos[id]; !ok {
			return "", fmt.Errorf("missing light %d", id)
		}
	}

	// Anchor light 1, then try both axis orders and both signs for each axis.
	for _, swap := range []bool{false, true} {
		for _, sx := range []int{1, -1} {
			for _, sy := range []int{1, -1} {
				transform := func(id int) image.Point {
					d := pos[id].Sub(pos[1])
					if swap {
						d.X, d.Y = d.Y, d.X
					}
					return anchors[0].Add(image.Pt(sx*d.X, sy*d.Y))
				}
				if transform(2) == anchors[1] && transform(3) == anchors[2] {
					if *day06SVG != "" {
						coords := make(map[int]image.Point, len(grid))
						for _, id := range grid {
							coords[id] = transform(id)
						}
						if err := g.renderSVG(grid, side, target, coords, *day06SVG); err != nil {
							return "", err
						}
					}
					p := transform(target)
					return fmt.Sprintf("%d,%d", p.X, p.Y), nil
				}
			}
		}
	}
	return "", fmt.Errorf("no grid orientation matches the three reference lights")
}

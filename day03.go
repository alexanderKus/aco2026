package main

import (
	"strconv"
	"strings"
)

func day03Part1(input string) (string, error) {
	arr := strings.Split(strings.TrimSpace(input), "\n")
	total := 0
	for i := range arr {
		for j := range arr[0] {
			if arr[i][j] == '.' {
				continue
			}
			for k := 1; i+k < len(arr) && j+k < len(arr[0]); k++ {
				if arr[i][j] == arr[i+k][j] && arr[i][j] == arr[i][j+k] && arr[i][j] == arr[i+k][j+k] {
					total += 1
				}
			}
		}
	}
	return strconv.Itoa(total), nil
}

type Point struct {
	X, Y int
}

func day03Part2(input string) (string, error) {
	arr := strings.Split(strings.TrimSpace(input), "\n")
	points := make([]Point, 0, len(input))
	set := make(map[Point]struct{}, len(input))
	for i := range arr {
		for j := range arr[i] {
			if arr[i][j] == '#' {
				p := Point{i, j}
				points = append(points, p)
				set[p] = struct{}{}
			}
		}
	}

	total := 0
	findSquare := func(a, b Point) {
		if a == b {
			return
		}

		dx := b.X - a.X
		dy := b.Y - a.Y

		c := Point{b.X - dy, b.Y + dx}
		d := Point{a.X - dy, a.Y + dx}
		_, cExists := set[c]
		_, dExists := set[d]

		if cExists && dExists {
			total += 1
		}

		e := Point{b.X + dy, b.Y - dx}
		f := Point{a.X + dy, a.Y - dx}
		_, eExists := set[e]
		_, fExists := set[f]

		if eExists && fExists {
			total += 1
		}
	}

	for i := 0; i < len(points); i++ {
		for j := i + 1; j < len(points); j++ {
			findSquare(points[i], points[j])
		}
	}

	return strconv.Itoa(total / 4), nil
}

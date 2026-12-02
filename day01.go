package main

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

type Entry struct {
	n int
	f int
}

func day01Part1(input string) (string, error) {
	count := make(map[int]int)
	all := []Entry{}
	for _, l := range strings.Split(strings.TrimSpace(input), "\n") {
		ll, _ := strconv.Atoi(strings.TrimSpace(l))
		if c, ok := count[ll]; ok {
			count[ll] = c + 1
		} else {
			count[ll] = 1
		}
	}
	for v, c := range count {
		all = append(all, Entry{v, c})
	}
	slices.SortFunc(all, func(a, b Entry) int {
		return cmp.Compare(b.f, a.f)
	})
	return strconv.Itoa(all[0].n * all[1].n * all[2].n), nil
}

func day01Part2(input string) (string, error) {
	count := make(map[int]int)
	all := []Entry{}
	for _, l := range strings.Split(strings.TrimSpace(input), "\n") {
		ll, _ := strconv.Atoi(strings.TrimSpace(l))
		if c, ok := count[ll]; ok {
			count[ll] = c + 1
		} else {
			count[ll] = 1
		}
	}
	for v, c := range count {
		all = append(all, Entry{v, c})
	}
	slices.SortFunc(all, func(a, b Entry) int {
		return cmp.Compare(a.f, b.f)
	})
	return strconv.Itoa(all[0].n * all[1].n * all[2].n), nil
}

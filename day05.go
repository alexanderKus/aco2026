package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func day05Part1(input string) (string, error) {
	items := strings.Split(input, " ")
	var calculated []int
	for _, a := range items {
		for _, b := range items {
			for _, c := range items {
				res := []string{a, b, c}
				calculated = append(calculated, compute(res))
			}
		}
	}

	slices.Sort(calculated)
	slices.Reverse(calculated)

	total := 0
	seen := make(map[int]bool)
	for _, n := range calculated {
		if !seen[n] {
			seen[n] = true
			total += n
		}
	}
	return strconv.Itoa(total), nil
}

func compute(ops []string) int {
	fmt.Printf("%s\n", ops)
	t := "0"
	for _, val := range ops {
		op := val[1 : len(val)-1]
		if op == "bksp" {
			//fmt.Println("bksp")
			if len(t) > 1 {
				t = t[:len(t)-1]
			} else {
				t = "0"
			}
		} else if op == "oct" {
			//fmt.Println("oct")
			t1, _ := strconv.Atoi(t)
			t = strconv.FormatInt(int64(t1), 8)
		} else if strings.Contains(op, "->") {
			//fmt.Println("->")
			parts := strings.Split(op, "->")
			from := parts[0]
			to := parts[1]
			t = strings.ReplaceAll(t, from, to)
		} else if _, err := strconv.Atoi(op); err == nil {
			//fmt.Println("int")
			t += op
		} else if op[0] == '*' {
			//fmt.Println("*")
			val, _ := strconv.Atoi(op[1:])
			t1, _ := strconv.Atoi(t)
			t = strconv.Itoa(t1 * val)
		} else if op[0] == '/' {
			//fmt.Println("/")
			val, _ := strconv.Atoi(op[1:])
			t1, _ := strconv.Atoi(t)
			t = strconv.Itoa(t1 / val)
		}
	}
	result, _ := strconv.Atoi(t)
	return result
}

func day05Part2(input string) (string, error) {
	buttons := strings.Fields(input)
	for i, button := range buttons {
		buttons[i] = strings.Trim(button, "[]")
	}

	queue := []int{0}
	seen := [10000]bool{0: true}
	total := 0
	for head := 0; head < len(queue); head++ {
		current := queue[head]
		for _, button := range buttons {
			next := applyButton(current, button)
			if next >= len(seen) || seen[next] {
				continue
			}
			seen[next] = true
			queue = append(queue, next)
			total += next
		}
	}
	return strconv.Itoa(total), nil
}

func applyButton(current int, op string) int {
	var display string
	switch {
	case op == "bksp":
		return current / 10
	case op == "oct":
		display = strconv.FormatInt(int64(current), 8)
	case strings.HasPrefix(op, "*"):
		factor, err := strconv.Atoi(op[1:])
		if err != nil || factor < 0 || (current != 0 && factor > 9999/current) {
			return current
		}
		return current * factor
	case strings.HasPrefix(op, "/"):
		divisor, err := strconv.Atoi(op[1:])
		if err != nil || divisor <= 0 {
			return current
		}
		return current / divisor
	default:
		if from, to, ok := strings.Cut(op, "->"); ok {
			display = strings.ReplaceAll(strconv.Itoa(current), from, to)
		} else {
			display = strconv.Itoa(current) + op
		}
	}
	next, err := strconv.Atoi(display)
	if err != nil {
		return current
	}
	return next
}

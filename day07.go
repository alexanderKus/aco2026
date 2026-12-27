package main

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

type Known map[string]Point
type Unknown map[string]string

func day07Part1(input string) (string, error) {
	known := make(Known)
	unknown := make(Unknown)
	for _, line := range strings.Split(input, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		key, instruction, ok := strings.Cut(line, " is ")
		if !ok {
			return "", fmt.Errorf("invalid instruction %q", line)
		}
		if coords, ok := strings.CutPrefix(instruction, "at "); ok {
			var p Point
			if _, err := fmt.Sscanf(coords, "%d,%d", &p.X, &p.Y); err != nil {
				return "", fmt.Errorf("invalid coordinates for %s: %w", key, err)
			}
			known[key] = p
		} else {
			unknown[key] = instruction
		}
	}
	p := dfs("SHOVEL", &known, &unknown)
	r := fmt.Sprintf("%v,%v", p.X, p.Y)
	return r, nil
}

func dfs(key string, known *Known, unknown *Unknown) Point {
	if val, found := (*known)[key]; found {
		return val
	} else if inst, found := (*unknown)[key]; found {
		if strings.Contains(inst, "from") {
			if before, after, found := strings.Cut(inst, "from"); found {
				after = strings.TrimSpace(after)
				p := dfs(after, known, unknown)
				coord := strings.Split(strings.TrimSpace(before), ",")
				dx, _ := strconv.Atoi(coord[0])
				dy, _ := strconv.Atoi(coord[1])
				(*known)[key] = Point{p.X + dx, p.Y + dy}
				return (*known)[key]
			}
		} else if strings.Contains(inst, "between") {
			var p1, p2 string
			fmt.Sscanf(inst, "between %s and %s", &p1, &p2)
			p1, p2 = strings.TrimSpace(p1), strings.TrimSpace(p2)
			pp1 := dfs(p1, known, unknown)
			pp2 := dfs(p2, known, unknown)
			(*known)[key] = Point{(pp1.X + pp2.X) / 2, (pp1.Y + pp2.Y) / 2}
			return (*known)[key]
		}
	}
	panic(key)
}

// Each row uses the same coefficients for both coordinate equations.
type locationEquation struct {
	terms map[string]*big.Rat
	x, y  big.Rat
}

func (row *locationEquation) add(name string, value *big.Rat) {
	if row.terms[name] == nil {
		row.terms[name] = new(big.Rat)
	}
	if row.terms[name].Add(row.terms[name], value).Sign() == 0 {
		delete(row.terms, name)
	}
}

func parseLocationEquation(line string) (*locationEquation, error) {
	name, instruction, ok := strings.Cut(line, " is ")
	if !ok || name == "" {
		return nil, fmt.Errorf("invalid instruction %q", line)
	}
	row := &locationEquation{terms: make(map[string]*big.Rat)}
	if pair, ok := strings.CutPrefix(instruction, "between "); ok {
		a, b, ok := strings.Cut(pair, " and ")
		if !ok || a == "" || b == "" {
			return nil, fmt.Errorf("invalid midpoint %q", line)
		}
		// 2*name - a - b = (0, 0)
		row.add(name, big.NewRat(2, 1))
		row.add(a, big.NewRat(-1, 1))
		row.add(b, big.NewRat(-1, 1))
		return row, nil
	}

	row.add(name, big.NewRat(1, 1))
	coords, absolute := strings.CutPrefix(instruction, "at ")
	if !absolute {
		var base string
		coords, base, ok = strings.Cut(instruction, " from ")
		if !ok || base == "" {
			return nil, fmt.Errorf("invalid offset %q", line)
		}
		row.add(base, big.NewRat(-1, 1))
	}
	var x, y int64
	if _, err := fmt.Sscanf(coords, "%d,%d", &x, &y); err != nil {
		return nil, fmt.Errorf("invalid coordinates in %q: %w", line, err)
	}
	row.x.SetInt64(x)
	row.y.SetInt64(y)
	return row, nil
}

func day07Part2(input string) (string, error) {
	pivots := make(map[string]*locationEquation)
	for _, line := range strings.Split(input, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		row, err := parseLocationEquation(line)
		if err != nil {
			return "", err
		}

		// Eliminate other names in alphabetical order, leaving X for last.
		// This isolates X even when unrelated locations remain undetermined.
		for len(row.terms) > 0 {
			name := "X"
			for key := range row.terms {
				if key != "X" && (name == "X" || key < name) {
					name = key
				}
			}
			factor := row.terms[name]
			pivot := pivots[name]
			if pivot == nil {
				// Normalize the new pivot to 1 without mutating the divisor.
				divisor := new(big.Rat).Set(factor)
				for _, c := range row.terms {
					c.Quo(c, divisor)
				}
				row.x.Quo(&row.x, divisor)
				row.y.Quo(&row.y, divisor)
				pivots[name] = row
				break
			}

			// Subtract factor * pivot, cancelling the selected variable.
			delete(row.terms, name)
			var product big.Rat
			for key, c := range pivot.terms {
				if key != name {
					product.Mul(factor, c)
					row.add(key, product.Neg(&product))
				}
			}
			row.x.Sub(&row.x, product.Mul(factor, &pivot.x))
			row.y.Sub(&row.y, product.Mul(factor, &pivot.y))
		}
		if len(row.terms) == 0 && (row.x.Sign() != 0 || row.y.Sign() != 0) {
			return "", fmt.Errorf("conflicting instruction %q", line)
		}
	}
	answer := pivots["X"]
	if answer == nil {
		return "", fmt.Errorf("coordinates of X are not uniquely determined")
	}
	return answer.x.RatString() + "," + answer.y.RatString(), nil
}

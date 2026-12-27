package main

import (
	"fmt"
	"math"
	"slices"
)

func day08Part1(input string) (string, error) {
	var seed string
	var start, length int
	fmt.Sscanf(input, "Seed: %s\nPassword start: %d\nPassword length: %d", &seed, &start, &length)
	end := start + length
	data := []byte(seed)
	for i := 0; len(data) < end; i++ {
		p := len(data)
		data = append(data, data[i:i+i+1]...)
		slices.Reverse(data[p:])
	}
	return string(data[start-1 : end-1]), nil
}

func day08Part2(input string) (string, error) {
	var seed string
	var start int64
	var length int
	fmt.Sscanf(input, "Seed: %s\nPassword start: %d\nPassword length: %d", &seed, &start, &length)
	const shift = 100_000_000_000_000
	first := start - 1 + shift
	password := make([]byte, length)
	for i := range password {
		password[i] = day08CharAt(seed, first+int64(i))
	}
	return string(password), nil
}

func day08CharAt(seed string, pos int64) byte {
	for pos >= int64(len(seed)) {
		d := pos - int64(len(seed))
		i := int64((math.Sqrt(8*float64(d)+1) - 1) / 2)
		blockStart := int64(uint64(i) * uint64(i+1) / 2)
		if blockStart > d {
			blockStart -= i
			i--
		}
		pos = 2*i - (d - blockStart)
	}
	return seed[pos]
}

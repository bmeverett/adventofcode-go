package main

import (
	"flag"
	"fmt"
	"slices"

	"github.com/bmeverett/adventofcode-go/utils"
)

func main() {
	var part int
	flag.IntVar(&part, "part", 1, "part 1 or 2")
	flag.Parse()
	fmt.Println("Running part", part)

	input := utils.ReadFile("./input.txt")
	output := run(input, part)
	fmt.Println(output)
}

func run(input string, part int) string {

	total := 0
	colorIndex := 0
	colors := []rune{'r', 'o', 'y', 'g', 'b', 'v'}

	instructions := []rune(input)
	if part == 2 {
		counts := make([]int, len(colors))
		for _, instruction := range instructions {
			index := slices.Index(colors, instruction)
			if index < 0 {
				panic(fmt.Sprintf("invalid color instruction %q", instruction))
			}
			counts[index]++
		}

		ordered := make([]rune, 0, len(instructions))
		current := colorIndex
		for len(ordered) < len(instructions) {
			for distance := len(colors); distance > 0; distance-- {
				next := (current + distance) % len(colors)
				if counts[next] > 0 {
					ordered = append(ordered, colors[next])
					counts[next]--
					current = next
					break
				}
			}
		}
		instructions = ordered
	}

	for i := 0; i < len(instructions); i++ {
		found := false
		count := 0
		for {
			if instructions[i] == colors[colorIndex] {
				if count == 0 {
					count = 6
				}
				total += count
				found = true
			} else {
				colorIndex++
				count++
				if colorIndex >= len(colors) {
					colorIndex = 0
				}
			}
			if found {
				break
			}
		}

	}

	return fmt.Sprint(total)
}

package main

import (
	"flag"
	"fmt"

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
	colors := []string{"r", "o", "y", "g", "b", "v"}
	for i := 0; i < len(input); i++ {
		found := false
		count := 0
		for {
			if string(input[i]) == colors[colorIndex] {
				if count == 0 {
					count = 6
				}
				total += count
				found = true
				fmt.Println("Found", string(input[i]), "after", count, "steps")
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

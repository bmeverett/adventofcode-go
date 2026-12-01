package main

import (
	"flag"
	"fmt"
	"strings"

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

type Instruction struct {
	Left  string
	Right string
}

func run(input string, part int) int {
	sum := 0
	lines := strings.Split(input, "\n")

	for _, r := range lines {
		

	}

	return sum

}

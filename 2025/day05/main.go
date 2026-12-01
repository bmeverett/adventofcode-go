package main

import (
	"flag"
	"fmt"
	"sort"
	"strconv"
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

type Range struct {
	Low  int
	High int
}

func run(input string, part int) int {

	sum := 0
	lines := strings.Split(input, "\n")
	ingredients := false
	ranges := make([]Range, 0)

	for _, line := range lines {

		if line == "" {
			ingredients = true
			continue
		}

		if !ingredients {
			first, _ := strconv.Atoi(strings.Split(line, "-")[0])
			second, _ := strconv.Atoi(strings.Split(line, "-")[1])
			r := Range{
				Low:  first,
				High: second,
			}
			ranges = append(ranges, r)
		} else {
			if part == 1 {
				ingred, _ := strconv.Atoi(line)
				for _, r := range ranges {
					if ingred >= r.Low && ingred <= r.High {
						sum++
						break
					}
				}
			} else {
				sort.Slice(ranges, func(i, j int) bool {
					return ranges[i].Low < ranges[j].High
				})
				break
			}

		}
	}

	return sum
}

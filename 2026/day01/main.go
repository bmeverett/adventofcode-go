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

func run(input string, part int) string {

	res := map[int]int{}
	lines := strings.Split(input, "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		num, _ := strconv.ParseInt(line, 10, 0)
		res[int(num)]++
	}

	// sort res by value
	type kv struct {
		Key   int
		Value int
	}
	var ss []kv
	for k, v := range res {
		ss = append(ss, kv{k, v})
	}
	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Value > ss[j].Value
	})

	if part == 1 {
		return fmt.Sprint(ss[0].Key * ss[1].Key * ss[2].Key)
	} else {
		len := len(ss)
		return fmt.Sprint(ss[len-1].Key * ss[len-2].Key * ss[len-3].Key)
	}

}

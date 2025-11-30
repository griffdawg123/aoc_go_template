package day99

import (
	"fmt"

	"github.com/griffdawg123/aoc2023/utils"
)

type Puzzle struct {
	Day *utils.Day
}

func (p Puzzle) TestPart1() {
	fmt.Println(p.Day.TestData1)
}

func (p Puzzle) SolvePart1() {
	fmt.Println(p.Day.InputData1)
}

func (p Puzzle) TestPart2() {
	fmt.Println(p.Day.TestData2)
}

func (p Puzzle) SolvePart2() {
	fmt.Println(p.Day.InputData2)
}

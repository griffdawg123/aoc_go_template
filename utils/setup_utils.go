package utils

import "fmt"

type Puzzle interface {
	TestPart1()
	TestPart2()
	SolvePart1()
	SolvePart2()
}

type Day struct {
	TestData1  []string
	TestData2  []string
	InputData1 []string
	InputData2 []string
}

func NewDay(day int) *Day {
	td1_path := fmt.Sprintf("day%02d/testdata1.txt", day)
	td2_path := fmt.Sprintf("day%02d/testdata2.txt", day)
	id1_path := fmt.Sprintf("day%02d/input1.txt", day)
	id2_path := fmt.Sprintf("day%02d/input2.txt", day)

	td1, err := ReadFile(td1_path)
	if err != nil {
		panic(err)
	}
	td2, err := ReadFile(td2_path)
	if err != nil {
		panic(err)
	}
	id1, err := ReadFile(id1_path)
	if err != nil {
		panic(err)
	}
	id2, err := ReadFile(id2_path)
	if err != nil {
		panic(err)
	}

	return &Day{
		TestData1:  SplitLines(td1),
		TestData2:  SplitLines(td2),
		InputData1: SplitLines(id1),
		InputData2: SplitLines(id2),
	}
}

package main

import (
	"flag"
	"fmt"
	"os"
	"steveandkureen/advent_2023/days"
)

func main() {
	currentDay := flag.Int("day", 1, "day to run")
	isTest := flag.Bool("test", false, "is test data")
	isStep2 := flag.Bool("step2", false, "is step 2")

	flag.Parse()

	fmt.Printf("Running Day %d (test mode: %v) step2 %v\n", *currentDay, *isTest, *isStep2)

	fileName := getFileName(*currentDay, *isTest)
	byteData, err := os.ReadFile(fileName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file %s: %v\n", fileName, err)
		os.Exit(1)
	}

	data := string(byteData)
	var result string
	switch *currentDay {
	case 1:
		days.ExecuteDay1(data, *isTest, *isStep2)
		result = days.GetResults1()
	case 2:
		days.ExecuteDay2(data, *isTest, *isStep2)
		result = days.GetResults2()
	default:
		fmt.Fprintf(os.Stderr, "Day %d not implemented yet\n", *currentDay)
		os.Exit(1)
	}

	fmt.Printf("Result: %s\n", result)
}

func getFileName(day int, isTest bool) string {
	suffix := "final.txt"
	if isTest {
		suffix = "example.txt"
	}
	return fmt.Sprintf("./data/day%d_%s", day, suffix)
}

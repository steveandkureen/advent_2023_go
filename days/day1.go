package days

import (
	"fmt"
	"strconv"
	"strings"
)

var results1 []string
var numbers = map[string]rune{
	"zero":  '0',
	"one":   '1',
	"two":   '2',
	"three": '3',
	"four":  '4',
	"five":  '5',
	"six":   '6',
	"seven": '7',
	"eight": '8',
	"nine":  '9',
}

func ExecuteDay1(data string, isTest bool, isStep2 bool) {
	if !isStep2 {
		SolveStepOne(data, isTest)
	} else {
		SolveStepTwo(data, isTest)
	}
}

func GetResults1() string {
	result := 0
	for _, line := range results1 {
		fmt.Println(line)
		val, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		result += val
	}
	return strconv.Itoa(result)
}

func SolveStepOne(data string, isTest bool) {
	lines := strings.Split(data, "\n")
	for _, line := range lines {
		var first rune = 'a'
		var last rune = 'a'
		for _, c := range line {
			if c >= '0' && c <= '9' {
				if first == 'a' {
					first = c
					last = c
				} else {
					last = c
				}
			}
		}
		results1 = append(results1, fmt.Sprintf("%c%c", first, last))
	}
}

func SolveStepTwo(data string, isTest bool) {
	lines := strings.Split(data, "\n")
	currentWord := ""
	for _, line := range lines {
		var first rune = 'a'
		var last rune = 'a'
		for _, c := range line {
			if c >= '0' && c <= '9' {
				if first == 'a' {
					first = c
					last = c
				} else {
					last = c
				}
				currentWord = ""
			} else {
				currentWord += string(c)
				for num := range numbers {
					if strings.HasSuffix(currentWord, num) {
						if first == 'a' {
							first = numbers[num]
							last = numbers[num]
						} else {
							last = numbers[num]
						}

					}
				}
			}
		}
		results1 = append(results1, fmt.Sprintf("%c%c", first, last))
	}
}

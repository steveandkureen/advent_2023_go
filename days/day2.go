package days

import (
	"fmt"
	"strconv"
	"strings"
)

var results2 string
var games []Game

func ExecuteDay2(data string, isTest bool, isStep2 bool) {
	fmt.Println("Executing Day 2", isTest, isStep2)
	parseGames(data)
	if !isStep2 {
		calcResultsOne()
	} else {
		calcResultsTwo()
	}
}

func GetResults2() string {
	return results2
}

func calcResultsOne() {
	result := 0
	for _, game := range games {
		gameWorked := true
		for _, round := range game.Rounds {
			if round.Blue > 14 {
				fmt.Printf("Game %s failed\n", game.Id)
				gameWorked = false
				break
			} else if round.Green > 13 {
				fmt.Printf("Game %s failed\n", game.Id)
				gameWorked = false
				break
			} else if round.Red > 12 {
				fmt.Printf("Game %s failed\n", game.Id)
				gameWorked = false
				break
			}
		}
		if gameWorked == true {
			fmt.Printf("Game %s worked\n", game.Id)
			val, _ := strconv.Atoi(game.Id)
			result += val
		}
	}
	results2 = fmt.Sprintf("%d", result)
}

func calcResultsTwo() {
	result := 0
	for _, game := range games {
		red, green, blue := MaxRounds(game.Rounds)
		res := red * green * blue
		fmt.Printf("Game %s: %d\n", game.Id, res)
		result += res
	}
	results2 = fmt.Sprintf("%d", result)
}

func MaxRounds(rounds []Round) (maxRed, maxGreen, maxBlue int) {
	for _, r := range rounds {
		if r.Red > maxRed {
			maxRed = r.Red
		}
		if r.Green > maxGreen {
			maxGreen = r.Green
		}
		if r.Blue > maxBlue {
			maxBlue = r.Blue
		}
	}
	return
}

func parseGames(data string) {
	for _, g := range strings.Split(data, "\n") {
		game := Game{}
		colon := strings.Index(g, ":")
		space := strings.Index(g, " ")
		game.Id = strings.TrimSpace(g[space:colon])
		gameData := strings.TrimPrefix(g, g[0:colon+1])
		for _, r := range strings.Split(strings.TrimSpace(gameData), ";") {
			round := Round{}
			for _, c := range strings.Split(strings.TrimSpace(r), ",") {
				parts := strings.Split(strings.TrimSpace(c), " ")
				if len(parts) != 2 {
					panic("color parsed wrong")
				}
				switch parts[1] {
				case "red":
					round.Red, _ = strconv.Atoi(parts[0])
				case "green":
					round.Green, _ = strconv.Atoi(parts[0])
				default:
					round.Blue, _ = strconv.Atoi(parts[0])
				}
			}
			game.Rounds = append(game.Rounds, round)
		}
		games = append(games, game)
	}
}

type Game struct {
	Id     string
	Rounds []Round
}

type Round struct {
	Red   int
	Blue  int
	Green int
}

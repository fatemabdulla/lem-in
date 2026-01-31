package utils

import (
	"fmt"
	"log"
	"main/models"
	"os"
	"strconv"
	"strings"
)

var rooms = make(map[string]*models.Room)
var NumberOfAnts int

func ParseInputFile(args []string, res *models.Result) {
	rooms = make(map[string]*models.Room)
	if len(args) != 2 {
		printUsage()
	}
	inputFile := args[1]

	if !strings.HasSuffix(inputFile, ".txt") {
		fmt.Println(inputFile + " has to be a .txt file.")
		os.Exit(1)
	}

	_, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println(inputFile + " was not found.")
		os.Exit(1)
	}
	fetch(inputFile, res)
}

func fetch(inputFile string, res *models.Result) {
	startExists := false
	endExists := false
	nextIsStart := false
	nextIsEnd := false
	connectionsSectionEntered := false
	roomsSectionEnded := false
	antsRead := false

	content, err := os.ReadFile(inputFile)
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(string(content), "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "#") &&
			line != "##start" &&
			line != "##end" {
			continue
		}

		if !antsRead {
			getNumberOfAnts(line)
			res.NumberOfAnts = NumberOfAnts
			antsRead = true
			continue
		}

		if line == "##start" {
			if startExists {
				fmt.Println("ERROR: ##start declared twice")
				os.Exit(1)
			}
			nextIsStart = true
			continue
		}

		if line == "##end" {
			if endExists {
				fmt.Println("ERROR: ##end declared twice")
				os.Exit(1)
			}
			nextIsEnd = true
			continue
		}

		if strings.Contains(line, " ") && !strings.Contains(line, "-") {
			if roomsSectionEnded {
				fmt.Println("ERROR: room declared after links")
				os.Exit(1)
			}

			roomName := ParseRoom(line)

			if nextIsStart {
				res.StartRoom = rooms[roomName]
				startExists = true
				nextIsStart = false
			}
			if nextIsEnd {
				res.EndRoom = rooms[roomName]
				endExists = true
				nextIsEnd = false
			}
			continue
		}

		if strings.Contains(line, "-") {
			if nextIsStart || nextIsEnd {
				fmt.Println("ERROR: ##start or ##end not followed by a room")
				os.Exit(1)
			}
			connectionsSectionEntered = true
			roomsSectionEnded = true
			ParseConnections(line, res)
			continue
		}

		fmt.Println("ERROR: invalid data format")
		os.Exit(1)
	}

	if !antsRead {
		fmt.Println("ERROR: missing ants count")
		os.Exit(1)
	}
	if !startExists || !endExists {
		fmt.Println("ERROR: start or end room missing")
		os.Exit(1)
	}
	if !connectionsSectionEntered {
		fmt.Println("ERROR: no connections found")
		os.Exit(1)
	}

	res.Rooms = rooms
	BuildConnectionsList(res)
}

func PrintResult(res *models.Result) {
	fmt.Println("Number of Ants:", res.NumberOfAnts)
	fmt.Println("Rooms:")
	for name, room := range res.Rooms {
		connections := []string{}
		for _, conn := range room.Connections {
			connections = append(connections, conn.Name)
		}
		fmt.Printf("%s (X: %d, Y: %d) -> Connections: %v\n",
			name, room.X, room.Y, connections)
	}
}
func getNumberOfAnts(line string) {
	var convErr error
	line = strings.TrimSpace(line)
	NumberOfAnts, convErr = strconv.Atoi(line)
	if convErr != nil || NumberOfAnts <= 0 || NumberOfAnts > 10000 {
		fmt.Println("ERROR: invalid ants count.")
		os.Exit(1)
	}

}

func printUsage() {
	fmt.Println("Usage: go run . data.txt")
	os.Exit(1)
}

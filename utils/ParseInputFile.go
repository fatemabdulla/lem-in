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

	//check suffix
	if !strings.HasSuffix(inputFile, ".txt") {
		fmt.Println(inputFile + " has to be a .txt file.")
		os.Exit(1)
	}

	//check if file exists
	_, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println(inputFile + " was not found.")
		os.Exit(1)
	}
	//TODO: MAYBE -- check the input file for extra things like: AR - invalid syntax - missing things

	//fetch data
	fetch(inputFile, res)
}

func fetch(inputFile string, res *models.Result) {
	// flags:
	startExists := false
	endExists := false

	//these 2 vars r for setting start and end rooms
	nextIsStart := false
	nextIsEnd := false

	connectionsSectionEntered := false

	content, err := os.ReadFile(inputFile)
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(string(content), "\n")

	for i, line := range lines {
		line = strings.TrimSpace(line)
		if i == 0 && startExists == false {
			getNumberOfAnts(line)
			if NumberOfAnts > 0 {
				res.NumberOfAnts = NumberOfAnts
			}
		}
		if (strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "##")) || strings.TrimSpace(line) == "" {
			continue // to skip the following cases: #start
		}
		// mark/store rooms esp start and end
		if strings.TrimSpace(line) == "##start" {
			if startExists {
				fmt.Println("##start is declared twice in your input file.\nProvide better input file.")
				os.Exit(1)
			}
			nextIsStart = true
			continue
		}

		// Mark next room as end
		if strings.TrimSpace(line) == "##end" {
			if endExists {
				fmt.Println("##end is declared twice in your input file.\nProvide better input file.")
				os.Exit(1)
			}
			nextIsEnd = true
			continue
		}

		// parse/store/read rooms data
		if strings.Contains(line, " ") && !strings.Contains(line, "-") {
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
		}

		if strings.Contains(line, "-") { // AKA there is a connection line
			connectionsSectionEntered = true
			ParseConnections(line, res)
		}
	}

	// evaluate flags
	if startExists == false || endExists == false {
		fmt.Println("ERROR: start and end are not defined properly!!!")
		os.Exit(1)
	} else if connectionsSectionEntered == false {
		fmt.Println("ERROR: Rooms provided don't contain any connections (neighbors).")
		os.Exit(1)
	}

	res.Rooms = rooms

	BuildConnectionsList(res)
	//PrintResult(res)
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
		fmt.Printf("ERROR: invalid ants count.")
		os.Exit(1)
	}

}

func printUsage() {
	fmt.Println("Usage: go run . data.txt")
	os.Exit(1)
}

package utils

import (
	"fmt"
	"log"
	"main/models"
	"os"
	"strconv"
	"strings"
)

// init the whole map for the rooms etc
var res = models.Result{}
var rooms = make(map[string]models.Room)
var NumberOfAnts int

func ParseInput(args []string) {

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

	//extract initail data like rooms - tunnels etc..
	fetch(inputFile)
}

func fetch(inputFile string) {
	// flags:
	//for making sure no ##start & ##end are dupelicated
	startExists := false
	endExists := false
	connectionsSectionEntered := false

	content, err := os.ReadFile(inputFile)
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(string(content), "\n")

	for i, line := range lines {
		if i == 0 && startExists == false {
			getNumberOfAnts(line)
		}
		if (strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "##")) || strings.TrimSpace(line) == "" {
			continue
		}
		// mark/store rooms esp start and end
		if strings.TrimSpace(line) == "##start" {
			//nxtLine := lines[i+1]
			if startExists {
				fmt.Println("##start is declared twice in your input file.\nProvide better input file.")
				os.Exit(1)
			}
			startExists = true
		}
		if strings.TrimSpace(line) == "##end" {
			//nxtLine := lines[i+1]
			if endExists {
				fmt.Println("##end is declared twice in your input file.\nProvide better input file.")
				os.Exit(1)
			} else if !startExists {
				fmt.Println("##end was declared before the ##start in your input file.\nProvide better input file.")
				os.Exit(1)
			}
			endExists = true
		}
		// parse/store/read rooms data
		if strings.Contains(line, " ") {

			parts := strings.Fields(line)
			if len(parts) != 3 {
				fmt.Println("ERROR: Invalid Format at line: ", line)
			}

			name := parts[0]

			if strings.HasPrefix(name, "L") || strings.HasPrefix(name, "#") {
				fmt.Println("ERROR: Invalid Format! at line: ", line)
			}

			x, errx := strconv.Atoi(parts[1])
			y, erry := strconv.Atoi(parts[2])
			if errx != nil || erry != nil {
				fmt.Println("ERROR: Invalid Format! at line: ", line)
			}

			r := models.Room{
				Name: name,
				X:    x,
				Y:    y,
			}
			rooms[name] = r
			//TODO: before adding it check if the room alr exitsts
			//rooms = append(rooms, r)
		}

		if strings.Contains(line, "-") {
			connectionsSectionEntered = true

			link := strings.Split(line, "-")
			if len(link) != 2 {
				fmt.Errorf("ERROR: invalid link format")
			}

			left := link[0]
			right := link[1]

			if left == right {
				fmt.Errorf("ERROR: you cannot link the room to itself") // to avoid same room link
			}

			leftRoom, ok1 := rooms[left]
			rightRoom, ok2 := rooms[right]
			if !ok1 || !ok2 {
				fmt.Errorf("ERROR: tunnel refers to unknown room")
			}

			for _, n := range leftRoom.Connections {
				if n.Name == rightRoom.Name {
					fmt.Errorf("ERROR: this tunnel already exists") // to avoid duplicate links
				}
			}

			leftRoom.Connections = append(leftRoom.Connections, rightRoom)
			rightRoom.Connections = append(rightRoom.Connections, leftRoom)

		}

	}
	if startExists == false || endExists == false {
		fmt.Println("ERROR: start and end are not defined properly!!!")
	} else if connectionsSectionEntered == false {
		fmt.Println("ERROR: Rooms provided don't contain any connections (neighbors).")

	}
	// Identify ##start and ##end markers
	// Parse room definitions (name x y)
	// Parse tunnel connections (room1-room2)
	// Handle comments (lines starting with #)
	fmt.Println(rooms)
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

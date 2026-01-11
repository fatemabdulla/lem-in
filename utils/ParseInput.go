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
var rooms = []models.Room{}

func ParseInput(args []string) {
	//fileExist := false
	// var inputFile string

	if len(args) != 2 {
		printUsage()
	}
	inputFile := args[1]

	//check suffix
	if !strings.HasSuffix(inputFile, ".txt") {
		fmt.Println(inputFile + " has to be a .txt file.")
		os.Exit(1)
	}

	//check if data file exists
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

	content, err := os.ReadFile(inputFile)
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(string(content), "\n")

	// to get # of ants -- first line of the file
	var NumberOfAnts int
	var convErr error

	//for making sure no ##start & ##end are dupelicated
	startExists := false
	endExists := false

	for i, line := range lines {
		if i == 0 { // get # of ants
			line = strings.TrimSpace(line)
			NumberOfAnts, convErr = strconv.Atoi(line)
			if convErr != nil || NumberOfAnts <= 0 || NumberOfAnts > 10000 {
				fmt.Printf("ERROR: invalid ants count")
				os.Exit(1)
			}
			fmt.Print(NumberOfAnts)
		}
		// mark/store rooms esp start and end
		if strings.TrimSpace(line) == "##start" {
			//nxtLine := lines[i+1]
			startExists = true

			// parse/store/read rooms data
			if strings.Contains(line, " ") {

				parts := strings.Fields(line)
				if len(parts) != 3 {
					fmt.Println("ERROR: Invalid Format! at line: ", line)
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

				rooms = append(rooms, r)
			}

		}

		if startExists == false || endExists == false {
			fmt.Println("ERROR: start and end r not defined properly!!!")
		}

	}

	// Identify ##start and ##end markers
	// Parse room definitions (name x y)
	// Parse tunnel connections (room1-room2)
	// Handle comments (lines starting with #)

}

func printUsage() {
	fmt.Println("Usage: go run . data.txt")
	os.Exit(1)
}

package utils

import (
	"fmt"
	"os"
	"strings"
)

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
	//read line by line
	// Parse the number of ants (first line)
	// Identify ##start and ##end markers
	// Parse room definitions (name x y)
	// Parse tunnel connections (room1-room2)
	// Handle comments (lines starting with #)

}

func printUsage() {
	fmt.Println("Usage: go run . data.txt")
	os.Exit(1)
}

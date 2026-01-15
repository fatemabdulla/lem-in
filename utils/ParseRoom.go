package utils

import (
	"fmt"
	"main/models"
	"os"
	"strconv"
	"strings"
)

func ParseRoom(line string) string {
	parts := strings.Fields(line)
	if len(parts) != 3 {
		fmt.Println("ERROR: Invalid Format at line: ", line)
		os.Exit(1)
	}

	name := parts[0]

	if strings.HasPrefix(name, "L") || strings.HasPrefix(name, "#") {
		fmt.Println("ERROR: Invalid Format! at line: ", line)
		os.Exit(1)
	}

	// Check for duplicate room
	if _, exists := rooms[name]; exists {
		fmt.Println("ERROR: Duplicate room:", name)
		os.Exit(1)
	}

	x, errx := strconv.Atoi(parts[1])
	y, erry := strconv.Atoi(parts[2])
	if errx != nil || erry != nil {
		fmt.Println("ERROR: Invalid Format! at line: ", line)
		os.Exit(1)
	}

	r := &models.Room{
		Name:        name,
		X:           x,
		Y:           y,
		Connections: []*models.Room{},
	}
	rooms[name] = r

	return name
}

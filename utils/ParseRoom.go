package utils

import (
	"fmt"
	"main/models"
	"strconv"
	"strings"
)

func ParseRoom(line string) {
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

	r := &models.Room{
		Name: name,
		X:    x,
		Y:    y,
	}
	rooms[name] = r
	//TODO: before adding it check if the room alr exitsts
	//rooms = append(rooms, r)
}

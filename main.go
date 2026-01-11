package main

import (
	"main/utils"
	"os"
)

func main() {
	args := os.Args[0:]

	utils.ParseInput(args)
}

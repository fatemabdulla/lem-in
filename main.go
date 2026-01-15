package main

import (
	"main/models"
	"main/utils"
	"os"
)

var Result = &models.Result{}

func main() {
	args := os.Args[0:]

	utils.ParseInputFile(args, Result)

	utils.PrintGraph(Result) // delete later
}

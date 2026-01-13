package main

import (
	"fmt"
	"main/models"
	"main/utils"
	"os"
)

var Result = &models.Result{}

func main() {
	args := os.Args[0:]

	utils.ParseInputFile(args, Result)

	fmt.Println(Result)
}

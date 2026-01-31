package utils

import (
	"fmt"
	"log"
	"os"
)

func PrintFile(inputFile string) {

	content, err := os.ReadFile(inputFile)
	if err != nil {
		log.Fatal(err)
	}
	//lines := strings.Split(string(content), "\n")

	fmt.Println(string(content))
	fmt.Println()

}

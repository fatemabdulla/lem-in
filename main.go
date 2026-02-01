package main

import (
	"fmt"
	pathfinding "main/BFS"
	"main/models"

	"main/utils"
	"os"
)

func main() {
	res := &models.Result{}
	utils.ParseInputFile(os.Args, res)

	// print input file
	utils.PrintFile(os.Args[1])

	//find all paths
	paths := pathfinding.FindBestPathsHybrid(res.StartRoom, res.EndRoom, res.Rooms)

	if len(paths) == 0 {
		fmt.Println("ERROR: no path from start to end")
		os.Exit(1)
	}

	//distribute ants
	distribution := pathfinding.DistributeAnts(paths, res.NumberOfAnts)

	output := pathfinding.SimulateMovement(paths, distribution, res.NumberOfAnts)

	// Print moves
	for _, turn := range output {
		fmt.Println(turn)
	}
	fmt.Println("paths:", len(paths))
	fmt.Println("ants:", res.NumberOfAnts)
	fmt.Println("output turns:", len(output))
}

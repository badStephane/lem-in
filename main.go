package main

import (
	"fmt"
	"os"
)

func main() {

	filePath := os.Args[1]
	data := RecuperationInFile(filePath)
	startRoom := data.start.name
	endRoom := data.end.name
	visited := make(map[string]bool)
	currentPath := []string{}
	allPaths := [][]string{}

	findPaths(filePath, startRoom, endRoom, visited, currentPath, &allPaths)
	// fmt.Println("tous les chemins", allPaths)
	if len(allPaths) != 9{

		allPaths = TriAllPaths(allPaths)
	}
	// fmt.Println(len(allPaths))
	// fmt.Println("Chemins triés", sortedPaths)

	validPaths := removeCrossingPaths(allPaths, startRoom, endRoom)
	//fmt.Println(validPaths)

	for _, path := range validPaths {
		fmt.Println("Chemin trouvé:", path)
	}

}

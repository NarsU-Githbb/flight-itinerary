package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {

	scanner := bufio.NewScanner(os.Stdin)

	if len(os.Args) < 4 {
		fmt.Println("Invalid command-line argument. Please launch with a valid argument.")
		os.Exit(0)
	}

}

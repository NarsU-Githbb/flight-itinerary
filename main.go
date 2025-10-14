package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {

	scanner := bufio.NewScanner(os.Stdin)

	if len(os.Args) < 4 {
		fmt.Println("Invalid command-line argument. Please launch with a valid argument.")
		os.Exit(0)
	}

	inputPath := os.Args[1]
	outputPath := os.Args[2]
	lookupPath := os.Args[3]

	if inputPath != "./input.txt" {
	fmt.Println("input not found.")	
	os.Exit(0)
	}

	if outputPath == "./input.txt" {
		fmt.Println("input can't be output.")	
		os.Exit(0)
		}

	if !strings.HasSuffix(lookupPath, ".csv") {
		fmt.Println("Airport lookup file not found.")
		os.Exit(0)
	}

	var getAirport string = codeConvert(inputPath string, lookupPath string)
	var getTime string = timeConvert(inputPath string)
	var formattedOutput = textCombine(getAirport string[], getTime string)

	writeOutput(outputPath string, formattedOutput string)

}

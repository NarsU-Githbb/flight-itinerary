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

	var getAirport, err = codeConvert(inputPath, lookupPath)
	var getTime, err = timeConvert(getAirport)

	WriteOutput(outputPath, getTime)

}

func WriteOutput(outputPath string, getTime string) error {
	outputFile, err := os.OpenFile(outputPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	os.WriteFile(outputPath, []byte(getTime), 0644)
	if err != nil {
		return err
	}

	return nil
}

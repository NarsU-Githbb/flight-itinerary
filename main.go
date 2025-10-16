package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {

	if len(os.Args) > 3 {
		fmt.Println("itinerary usage:\n go run . ./input.txt ./output.txt ./airport-lookup.csv")
		os.Exit(0)
	}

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

	const (
		reset     = "\033[0m"
		bold      = "\033[1m"
		italic    = "\033[3m"
		underline = "\033[4m"
		blue      = "\033[34m"
		green     = "\033[32m"
		yellow    = "\033[33m"
		red       = "\033[31m"
	)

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

//Make the output formatting & fix errors - then test

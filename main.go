package main

import (
	"fmt"
	"os"
)

func main() {

	if len(os.Args) <= 3 {
		fmt.Println("itinerary usage:\n go run . ./input.txt ./output.txt ./airport-lookup.csv")
		os.Exit(0)
	}

	if len(os.Args) > 4 {
		fmt.Println("Invalid command-line argument. Please launch with a valid argument.")
		os.Exit(0)
	}

	inputPath := os.Args[1]
	outputPath := os.Args[2]
	lookupPath := os.Args[3]

	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		fmt.Println("Input not found.")
		os.Exit(1)
	}

	if _, err := os.Stat(lookupPath); os.IsNotExist(err) {
		fmt.Println("Airport lookup not found")
		os.Exit(1)
	}

	if inputPath != "./input.txt" {
		fmt.Println("input not found.")
		os.Exit(0)
	}

	if outputPath == "./input.txt" {
		fmt.Println("input can't be output.")
		os.Exit(0)
	}

	if lookupPath != "./airport-lookup.csv" {
		fmt.Println("airport lookup not found.")
		os.Exit(0)
	}

	getAirport, err := codeConvert(inputPath, lookupPath)
	if err != nil {
		fmt.Println("Airport lookup malformed")
		os.Exit(1)
	}
	getTime, err := timeConvert(getAirport)

	if err != nil {
		os.Exit(1)
	}

	fmt.Println(getTime)
	WriteOutput(outputPath, getTime)

}

func WriteOutput(outputPath string, getTime string) error {

	outputFile, err := os.OpenFile(outputPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	_, err = outputFile.Write([]byte(getTime))
	if err != nil {
		return err
	}
	defer outputFile.Close()
	return nil
}

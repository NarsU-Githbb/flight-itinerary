package main

import (
	"encoding/csv"
	"os"
)

//if

func ParsetoItinerary() {

	file, err := os.Open("airport-lookup.csv")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	//if csv index less than 5

	//call itinerary struct
}

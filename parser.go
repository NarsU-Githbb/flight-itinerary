package main

import (
	"encoding/csv"
	"os"
)


func codeConvert(inputPath string, lookupPath string) []string {

	openfile := os.Open(lookupPath)
	reader := csv.NewReader(openfile)
	header []string = reader.read()
	
	map[string]int {
	
	"name": 0,
	"icao_code": 3,
	"iata_code" : 4,
	}

	getIcao := make(map[string]string)
	getIata := make(map[string]string)
	getAirport := make(map[string]string)
	wholeList := reader.readAll()

for headerIndex, rows := range wholeList {
	switch i {
    case 1:
    headerIndex == 0 {
		append(getAirport)
	}
    case 2:
		headerIndex == 3 {
			append(getIcao)
		}
    case 3:
		headerIndex == 4 {
			append(getIata)
		}
    }

}
}
	
	//return getAirport = 
	//if csv index less than 5
	//call itinerary struct

func timeConvert(inputPath string) string {




}

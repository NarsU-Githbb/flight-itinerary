package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"reflect"
	"strings"
)

func codeConvert(inputPath string, lookupPath string) (string, error) {

	lookupfile, err := os.Open(lookupPath)
	if err != nil {
		return "", err
	}
	defer lookupfile.Close()
	reader := csv.NewReader(lookupfile)
	header, err := reader.Read()
	if err != nil {
		return "", err
	}

	Wanted_header := []string{"name", "iso_country", "municipality", "icao_code", "iata_code", "coordinates"}

	if !reflect.DeepEqual(header, Wanted_header) {
		fmt.Println("airport lookup malformed")
		os.Exit(0)
	}

	Vip_indexes := map[string]int{

		"Name":      0,
		"icao_code": 3,
		"iata_code": 4,
	}

	getIcao := make(map[string]string)
	getIata := make(map[string]string)
	wholeList, err := reader.ReadAll()
	if err != nil {
		return "", err
	}
	//readall means one row = one index (its a slice of rows: [][]string.) wholelist don't equal header!

	for _, rows := range wholeList {
		if len(rows) < 5 {
			fmt.Println("airport lookup malformed")
			os.Exit(0)
		}
		name := rows[Vip_indexes["name"]]
		icao := rows[Vip_indexes["icao_code"]]
		iata := rows[Vip_indexes["iata_code"]]

		if icao != "" {
			getIcao[icao] = name
		}
		if iata != "" {
			getIata[iata] = name
		}
	}

	inputfile, err := os.ReadFile(inputPath)
	if err != nil {
		return "", err
	}
	lines := string(inputfile)

	//turn inputfile into a string
	if strings.Contains(lines, "##") {
		start := strings.Index(lines, "##")
		iataCompare := lines[start+2 : start+6]
		iataReturn := lines[start : start+6]
		if name, ok := getIata[iataCompare]; ok {
			return name, nil
		}
		return iataReturn, nil
	} else if strings.Contains(lines, "#") {
		begin := strings.Index(lines, "#")
		icaoCompare := lines[begin+2 : begin+5]
		icaoReturn := lines[begin : begin+5]
		if name, ok := getIata[icaoCompare]; ok {
			return name, nil
		}
		return icaoReturn, nil
	}
	fmt.Println("airport lookup malformed")
	os.Exit(0)
	return "", nil
}

func timeConvert(inputPath string) string {

	switch time {
	case D:
		{ // D(2007-04-05T12:30−02:00). Dates must be displayed in the output as DD-Mmm-YYYY format. E.g. "05 Apr 2007"
		}
	case T12:
		{ //T12(2007-04-05T12:30−02:00). These must be displayed as "12:30PM (-02:00)".
		}
	case T24:
		{ //T24(2007-04-05T12:30−02:00). These must be displayed as "12:30 (-02:00)".
		}
	}

}

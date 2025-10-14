package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"reflect"
	"strings"
	"time"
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

	inputfile_airport, err := os.ReadFile(inputPath)
	if err != nil {
		return "", err
	}
	lines := string(inputfile_airport)

	//turn inputfile into a string
	if strings.Contains(lines, "##") {
		start := strings.Index(lines, "##")
		iataCompare := lines[start+2 : start+6]
		iataChange := lines[start : start+6]
		if name, ok := getIata[iataCompare]; ok {
			lines = strings.ReplaceAll(lines, iataChange, name)
		}
		return lines, nil

	} else if strings.Contains(lines, "#") {
		begin := strings.Index(lines, "#")
		icaoCompare := lines[begin+2 : begin+5]
		icaoChange := lines[begin : begin+5]
		if name, ok := getIata[icaoCompare]; ok {
			lines = strings.ReplaceAll(lines, icaoChange, name)
		}
		return lines, nil
	}
	fmt.Println("airport lookup malformed")
	os.Exit(0)
	return "", nil //only here to satisfy the compiler
}

func timeConvert(inputPath string) (string, error) {

	inputfile_time, err := os.ReadFile(inputPath)
	if err != nil {
		return "", err
	}
	data := string(inputfile_time)

	var timeType string

	if strings.Contains(data, "D(") {
		timeType = "D("
	} else if strings.Contains(data, "T12(") {
		timeType = "T12("
	} else if strings.Contains(data, "T24(") {
		timeType = "T24("
	} else {
		return data, nil
	}

	timeLayout := "15:04-07:00"
	dateLayout := "2006-01-02"
	timeEnd := strings.Index(data, ")")

	switch timeType {
	case "D(":
		{

			dateIndexStart := strings.Index(data, "D(")
			fulldate := data[dateIndexStart : dateIndexStart+timeEnd]
			dateUnformatted := data[dateIndexStart+2 : dateIndexStart+12]
			t, err := time.Parse(dateLayout, dateUnformatted)
			if err != nil {
				return data, nil
			}
			dateFixed := t.Format("02 Jan 2006")
			newDate := strings.Replace(data, fulldate, dateFixed, 1)
			return newDate, nil
		}
	case "T12(":
		{
			halfTimeIndexStart := strings.Index(data, "T12(")
			fulldate := data[halfTimeIndexStart : halfTimeIndexStart+timeEnd]
			halfTimeUnformatted := data[halfTimeIndexStart+15 : timeEnd-1]
			t, err := time.Parse(timeLayout, halfTimeUnformatted)
			if err != nil {
				return data, nil
			}
			halfTimeFixed := t.Format("03:04PM (-07:00)")
			newDate := strings.Replace(data, fulldate, halfTimeFixed, 1)
			return newDate, nil
		}
	case "T24(":
		{
			fullTimeIndexStart := strings.Index(data, "T24(")
			fulldate := data[fullTimeIndexStart : fullTimeIndexStart+timeEnd]
			fullTimeUnformatted := data[fullTimeIndexStart+15 : timeEnd-1]
			t, err := time.Parse(timeLayout, fullTimeUnformatted)
			if err != nil {
				return data, nil
			}
			fullTimeFixed := t.Format("15:04 (-07:00)")
			newDate := strings.Replace(data, fulldate, fullTimeFixed, 1)
			return newDate, nil
		}
	}
	return data, nil
}

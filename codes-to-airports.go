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

		"Name":         0,
		"municipality": 2,
		"icao_code":    3,
		"iata_code":    4,
	}

	type AirportInfo struct {
		Name         string
		Municipality string
	}

	getIcao := make(map[string]AirportInfo)
	getIata := make(map[string]AirportInfo)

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
		airport := rows[Vip_indexes["name"]]
		city := rows[Vip_indexes["municipality"]]
		icao := rows[Vip_indexes["icao_code"]]
		iata := rows[Vip_indexes["iata_code"]]

		info := AirportInfo{Name: airport, Municipality: city}

		if icao != "" {
			getIcao[icao] = info
		}
		if iata != "" {
			getIata[iata] = info
		}
	}

	inputfile_airport, err := os.ReadFile(inputPath)
	if err != nil {
		return "", err
	}

	content := strings.NewReplacer(
		"\v", "\n",
		"\f", "\n",
		"\r", "\n",
	).Replace(string(inputfile_airport))

	line := strings.Split(content, "\n")
	var builder strings.Builder
	check := false

	for _, piece := range line {
		trimmed := strings.TrimSpace(piece)
		if trimmed == "" {
			if check {
				continue
			}
			check = true
		} else {
			check = false
		}
		builder.WriteString(piece)
		builder.WriteString("\n")
	}

	lines := strings.TrimRight(builder.String(), "\n")

	if strings.Contains(lines, "##") || strings.Contains(lines, "*##") {
		start := strings.Index(lines, "##")
		useMunicipality := false

		if start > 0 && lines[start-1] == '*' {
			useMunicipality = true
			start-- // include '*' in replacement
		}

		iataCompare := lines[start+2 : start+6]
		iataChange := lines[start : start+6]
		if info, ok := getIata[iataCompare]; ok {
			replacement := info.Name
			if useMunicipality {
				replacement = info.Municipality
			}
			lines = strings.ReplaceAll(lines, iataChange, replacement)
			return lines, nil
		}
	} else if strings.Contains(lines, "#") || strings.Contains(lines, "*#") {
		begin := strings.Index(lines, "#")
		useMunicipality := false

		if begin > 0 && lines[begin-1] == '*' {
			useMunicipality = true
			begin--
		}
		icaoCompare := lines[begin+2 : begin+5]
		icaoChange := lines[begin : begin+5]
		if info, ok := getIata[icaoCompare]; ok {
			replacement := info.Name
			if useMunicipality {
				replacement = info.Municipality
			}
			lines = strings.ReplaceAll(lines, icaoChange, replacement)
			return lines, nil
		}
	}
	fmt.Println("airport lookup malformed")
	os.Exit(0)
	return "", nil //only here to satisfy the compiler
}

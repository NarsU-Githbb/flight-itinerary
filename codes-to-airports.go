package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

const (
	reset     = "\033[0m"
	bold      = "\033[1m"
	italic    = "\033[3m"
	underline = "\033[4m"
	blue      = "\033[34m"
	green     = "\033[32m"
	yellow    = "\033[33m"
	red       = "\033[31m" //might do something with these later.
// Adding them directly to .txt format doesn't work, but if you print output to a terminal then it formats as usual.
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
	for i := range header {
		header[i] = strings.TrimSpace(header[i])
	}

	Wanted_header := []string{"name", "iso_country", "municipality", "icao_code", "iata_code", "coordinates"}

	if len(header) != len(Wanted_header) {
		fmt.Println("airport lookup malformed")
		os.Exit(0)
	}
	for i := range header {
		if header[i] != Wanted_header[i] {
			fmt.Println("airport lookup malformed")
			os.Exit(0)
		}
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
	//wholelist don't equal header, since it's been read earlier.

	for _, rows := range wholeList {
		if len(rows) != 6 {
			fmt.Println("airport lookup malformed")
			os.Exit(0)
		}
		airport := rows[Vip_indexes["name"]]
		city := rows[Vip_indexes["municipality"]]
		icao := rows[Vip_indexes["icao_code"]]
		iata := rows[Vip_indexes["iata_code"]]

		info := AirportInfo{Name: airport, Municipality: city}

		if icao != "" { // if icao not empty, add it to info
			getIcao[icao] = info
		}
		if iata != "" {
			getIata[iata] = info
		}
	}

	inputfile, err := os.ReadFile(inputPath)
	if err != nil {
		return "", err
	}

	content := string(inputfile)
	content = strings.NewReplacer(
		"\r", "\n",
		"\f", "\n",
		"\v", "\n",
		"\\r", "\n",
		"\\f", "\n",
		"\\v", "\n",
	).Replace(content)

	line := strings.Split(content, "\n")
	var builder strings.Builder
	check := false

	for _, piece := range line {
		trimmed := strings.TrimSpace(piece)
		trimmed = strings.Join(strings.Fields(trimmed), " ")
		if trimmed == "" {
			if check {
				continue
			}
			check = true
		} else {
			check = false
		}
		builder.WriteString(trimmed)
		builder.WriteString("\n")
	}

	lines := strings.TrimRight(builder.String(), "\n")

	matched := false

	if strings.Contains(lines, "##") {
		for {
			start := strings.Index(lines, "##")
			if start == -1 || start+6 > len(lines) {
				break
			}

			icaoCompare := lines[start+2 : start+6]
			icaoChange := lines[start : start+6]

			if info, ok := getIcao[icaoCompare]; ok {
				replacement := bold + info.Name + reset
				lines = strings.ReplaceAll(lines, icaoChange, replacement)
				matched = true
			}
		}
	}
	if strings.Contains(lines, "#") {
		for {
			start := strings.Index(lines, "#")
			if start == -1 || start+4 > len(lines) {
				break
			}

			iataCompare := lines[start+1 : start+4]
			iataChange := lines[start : start+4]

			if info, ok := getIata[iataCompare]; ok {
				replacement := bold + info.Name + reset
				lines = strings.ReplaceAll(lines, iataChange, replacement)
				matched = true
			}
		}
	}
	if strings.Contains(lines, "**") {
		for {
			start := strings.Index(lines, "**")
			if start == -1 || start+6 > len(lines) {
				break
			}

			icaoCompare := lines[start+2 : start+6]
			icaoChange := lines[start : start+6]

			if info, ok := getIcao[icaoCompare]; ok {
				replacement := bold + red + info.Municipality + reset
				lines = strings.ReplaceAll(lines, icaoChange, replacement)
				matched = true
			} else {

				lines = lines[:start+2] + lines[start+2:]
			}
		}
	}
	if strings.Contains(lines, "*") {
		for {
			start := strings.Index(lines, "*")
			if start == -1 || start+4 > len(lines) {
				break
			}

			iataCompare := lines[start+1 : start+4]
			iataChange := lines[start : start+4]

			if info, ok := getIata[iataCompare]; ok {
				replacement := bold + red + info.Municipality + reset
				lines = strings.ReplaceAll(lines, iataChange, replacement)
				matched = true

			}
		}

	}
	if matched {
		return lines, nil
	}
	fmt.Println("airport lookup malformed")
	os.Exit(0)
	return "", nil
}

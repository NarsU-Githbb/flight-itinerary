package main

import (
	"strings"
	"time"
)

func timeConvert(getAirport string) (string, error) {

	data := string(getAirport)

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
	zululayout := "15:04Z"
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
			var halfTimeFixed string
			if strings.HasSuffix(halfTimeUnformatted, "Z") {
				t, err := time.Parse(zululayout, halfTimeUnformatted)
				if err != nil {
					return data, nil
				}
				halfTimeFixed = t.Format("03:04PM (-00:00)")
			} else {
				t, err := time.Parse(timeLayout, halfTimeUnformatted)
				if err != nil {
					return data, nil
				}
				halfTimeFixed = t.Format("03:04PM (-07:00)")

			}
			newDate := strings.Replace(data, fulldate, halfTimeFixed, 1)
			return newDate, nil
		}
	case "T24(":
		{
			fullTimeIndexStart := strings.Index(data, "T24(")
			fulldate := data[fullTimeIndexStart : fullTimeIndexStart+timeEnd]
			fullTimeUnformatted := data[fullTimeIndexStart+15 : timeEnd-1]
			var fullTimeFixed string
			if strings.HasSuffix(fullTimeUnformatted, "Z") {
				t, err := time.Parse(zululayout, fullTimeUnformatted)
				if err != nil {
					return data, nil
				}
				fullTimeFixed = t.Format("15:04 (-00:00)")
			} else {
				t, err := time.Parse(timeLayout, fullTimeUnformatted)
				if err != nil {
					return data, nil
				}

				fullTimeFixed = t.Format("15:04 (-07:00)")

			}
			newDate := strings.Replace(data, fulldate, fullTimeFixed, 1)
			return newDate, nil
		}
	}
	return data, nil
}

package main

import (
	"strings"
	"time"
)

func timeConvert(getAirport string) (string, error) {

	data := string(getAirport)
	timeLayout := "15:04-07:00"
	zululayout := "15:04Z"
	dateLayout := "2006-01-02"

	for {
		dateIndexStart := strings.Index(data, "D(")
		if dateIndexStart == -1 {
			break
		}
		dateEnd := strings.Index(data[dateIndexStart:], ")")
		if dateEnd == -1 {
			break
		}
		dateEnd += dateIndexStart // this is needed to find the absolute position in the whole data string

		fulldate := data[dateIndexStart : dateEnd+1]
		codelessdate := data[dateIndexStart+2 : dateEnd]
		datesplit := strings.Split(codelessdate, "T")
		if len(datesplit) != 2 {
			break
		}
		datePart := datesplit[0]
		var dateFixed string

		t, err := time.Parse(dateLayout, datePart)
		if err != nil {
			break
		}
		dateFixed = t.Format("02 Jan 2006")
		formattedDate := bold + green + dateFixed + reset

		data = strings.Replace(data, fulldate, formattedDate, 1)
	}

	for {
		halfTimeIndexStart := strings.Index(data, "T12(")
		if halfTimeIndexStart == -1 {
			break
		}
		halfTimeEnd := strings.Index(data[halfTimeIndexStart:], ")")
		if halfTimeEnd == -1 {
			break
		}
		halfTimeEnd += halfTimeIndexStart

		fulldate := data[halfTimeIndexStart : halfTimeEnd+1]
		codelessdate := fulldate[4 : len(fulldate)-1]
		datesplit := strings.Split(codelessdate, "T")
		if len(datesplit) != 2 {
			break
		}

		timePart := datesplit[1]
		var halfTimeFixed string

		if strings.HasSuffix(timePart, "Z") {
			t, err := time.Parse(zululayout, timePart)
			if err != nil {
				break
			}
			halfTimeFixed = t.Format("03:04PM (+00:00)")
		} else {
			t, err := time.Parse(timeLayout, timePart)
			if err != nil {
				break
			}
			halfTimeFixed = t.Format("03:04PM (-07:00)")

		}
		formattedHalfTime := bold + green + halfTimeFixed + reset
		data = strings.Replace(data, fulldate, formattedHalfTime, 1)
	}

	for {
		fullTimeIndexStart := strings.Index(data, "T24(")
		if fullTimeIndexStart == -1 {
			break
		}
		fullTimeEnd := strings.Index(data[fullTimeIndexStart:], ")")
		if fullTimeEnd == -1 {
			break
		}
		fullTimeEnd += fullTimeIndexStart

		fulldate := data[fullTimeIndexStart : fullTimeEnd+1]
		codelessdate := fulldate[4 : len(fulldate)-1]
		datesplit := strings.Split(codelessdate, "T")
		if len(datesplit) != 2 {
			break
		}
		timePart := datesplit[1]
		var fullTimeFixed string
		if strings.HasSuffix(timePart, "Z") {
			t, err := time.Parse(zululayout, timePart)
			if err != nil {
				break
			}
			fullTimeFixed = t.Format("15:04 (+00:00)")
		} else {
			t, err := time.Parse(timeLayout, timePart)
			if err != nil {
				break
			}

			fullTimeFixed = t.Format("15:04 (-07:00)")

		}
		formattedFullTime := bold + green + fullTimeFixed + reset
		data = strings.Replace(data, fulldate, formattedFullTime, 1)

	}
	if strings.Contains(data, "GREETING") {
		greet := bold + red + italic + "Have a pleasant journey!" + reset + "\n"
		data = strings.ReplaceAll(data, "GREETING", greet)
	}
	return data, nil
}

package main

//info coming from parser.go

func initiaryStruct() {

	type initiary struct {
		//iata code = # (3-letter code) aka index 3
		//icao code = ## (4-letter code) aka index 4
	}

}

// Dates and times are in a separate input file that is not defined. I can make one when I need to test the program

//input example:
// 1. D(2022-05-09T08:07Z)
//2. T12(2069-04-24T19:18-02:00)
//6. T24(2032-07-17T04:08+13:00)

//& the output will be:
// 1. 09 May 2022
// 2. 07:18PM (-02:00)
// 6. 04:08 (+13:00)

// input example:
//Your flight departs from #HAJ, and your destination is ##EDDW.

//& output:
//Your flight departs from Hannover Airport, and your destination is Bremen Airport.

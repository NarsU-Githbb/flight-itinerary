# Itenerary-prettifier

CLI tool that makes flight iteneraries more customer friendly! It changes icao & iata codes to correspondent airport names / city names. It also changes times & dates.

# Term info sheet

### Iata code:
Must start with ether '#' or '*' & followed by 3 letters. '#' will change your code to correspondent airport name.'*' will change it to city name instead. 

### Icao code: 
Must start with ether '##' or '**' & followed by 4 letters. '##' will change your code to correspondent airport name.'**' will change it to city name instead.

### Dates:
example input: D(2007-04-05T12:30−02:00) = example output: "05 Apr 2007"

### 12 Hour time:
example input: T12(2007-04-05T12:30−02:00) = example output: "12:30PM (-02:00)".

### 24 Hour time:
Example input: T24(2007-04-05T12:30−02:00) = example output: "12:30 (-02:00)".

### Zulu time:
If time has Z it's converted as "00:00" or 12.00am

### Formatted greeting:

When you write GREETING in your input - it prints formatted "Have a pleasant journey!" to your output. 

# How it works?

1. Clone the depository writing "git clone https://gitea.kood.tech/anssipeltoniemi/itinerary.git" into your terminal.
2. Make a input.txt file & add flight information.
- Example information: 

Your flight departs from #HAJ to your destination ##ZBAL.

Travel Date:D(2022-05-09T19:18-02:00)

Arriving to: **ZBAL

T12(2022-05-09T19:18-02:00)

GREETINGS

- The output would be: 

Your flight departs from Hannover Airport to your destination Alxa Left Banner Bayanhot Airport.

Travel Date:09 May 2022

Arriving to: Bayanhot

07:18PM (-02:00)

Have a pleasant journey!

3. Go to the depository directory called itinerary & write "go run . ./input.txt ./output.txt ./airport-lookup.csv"
4. Open you output file to see your formatted customer friendly flight itinerary.

# Requirements & Restrictions

### Input Itinerary File:
File named "input.txt" **MUST EXIST** at the project path. Without it, the CLI tool will not run. The file should contain text-based itinerary data formatted for administrators.If icao / iata / times / dates are not written in the same way as depicted on "Term Info Sheet", the program will output unformatted info as output. If the file is not found or you have any other file as input & not ./input.txt, the tool won't work.

### Output Itinerary File:

The program will automatically make an output file with your name of choice (so you can change ./output.txt to any other txt file of your choise like ./my_pals_dogs_uncles_parrots_flightplans.txt). This file will be overwritten with the new info every time you use the tool. You can't however add input.txt as your output or the tool won't work.

### Airport Lookup File:

File named "airport-lookup.csv" **MUST EXIST** at the project path. Without it, the CLI tool will not run. This is the required CSV file that maps airport codes like ICAO and IATA to full airport names / city names. It has to have a header row with the following columns (in this exact order):

**"name, iso_country, municipality, icao_code, iata_code, coordinates"**

You can't add any new columns, delete commas or have no missing / empty values in any row or column. If the file is malformed or missing, the tool won't work.

# If you need any help? 

Just write "go run . -h" to see itinary usage or open README.md for more detailed information. 

**I hope you find using this tool very helpful!**
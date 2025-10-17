# 🧳 Itinerary Prettifier ✈️

A **Go command-line tool** that prettifies raw flight itineraries into customer-friendly text.

---

## 🌍 Overview

**Anywhere Holidays** is a travel agent that books flights for customers.  
Administrators download text-based itineraries that are hard to read.  
This tool converts those admin-style itineraries into clean, human-friendly output.

---

## ⚙️ Usage

```bash
go run . ./input.txt ./output.txt ./airport-lookup.csv

🆘 Help Flag
go run . -h
Displays usage instructions.

🗂️ Arguments
Path to input file – the administrator’s raw itinerary text
Path to output file – where the prettified itinerary will be written
Path to airport lookup CSV – used to translate airport codes to names

✈️ Example
Input

Flight from #LAX to ##EGLL
Date: D(2023-08-15T12:30-02:00)
Departure: T12(2023-08-15T06:00-07:00)
Arrival: T24(2023-08-15T18:00+01:00)

Output

Flight from Los Angeles International Airport to London Heathrow Airport
Date: 15 Aug 2023
Departure: 06:00AM (-07:00)
Arrival: 18:00 (+01:00)


🧾 Airport Lookup CSV Format
Each row must have the following columns:

name	iso_country	municipality	icao_code	iata_code	coordinates

⚠️ If any column is missing or empty, the program prints
Airport lookup malformed and stops without writing output.

🕒 Date and Time Formatting
Code	    Example	                    Output	           Description
D(...)	    D(2023-08-15T12:30-02:00)	15 Aug 2023	       Date
T12(...)	T12(2023-08-15T06:00-07:00)	06:00AM (-07:00)   12-hour time
T24(...)	T24(2023-08-15T18:00+01:00)	18:00 (+01:00)	   24-hour time

🌀 If the offset is Z, it is displayed as (+00:00) (Zulu time).


🚫 Error Handling
Scenario	                Message
Wrong number of arguments	itinerary usage: go run . ./input.txt ./output.txt ./airport-lookup.csv
Input file missing	        Input not found
Airport lookup missing	    Airport lookup not found
Airport lookup malformed	Airport lookup malformed

No output file is created if there’s an error.


🌈 Bonus Features
You can enable optional formatting and fun features using flags.

🎨 Pretty Mode
Highlight airports, cities, and dates with colors and emojis:

go run . ./input.txt ./output.txt ./airport-lookup.csv -pretty
Example output:

🌍 Flight from 🛫 Los Angeles International Airport (Los Angeles) 
to 🛬 London Heathrow Airport (London)
📅 Date: 15 Aug 2023
⏰ Departure: 06:00AM (-07:00)
🕓 Arrival: 18:00 (+01:00)


🏙️ City Name Support
If the itinerary contains codes prefixed with *,
the tool converts them to city names instead of airport names.
Example:
*#LHR → London


🔄 Dynamic Column Order
The airport CSV can have columns in any order;
the header row is used as a reference.

🧠 Learning Outcomes
Reading and writing files in Go
Working with CSV data
String manipulation and regex usage
Command-line argument handling
Date/time parsing and formatting
Optional flags and terminal formatting

💬 Example Commands
# Run with plain output
go run . ./input.txt ./output.txt ./airport-lookup.csv

Optional Bonus Mode
Activate enhanced terminal output (colors, city names, emojis):
go run . ./input.txt ./output.txt ./airport-lookup.csv --bonus

Installation
Clone this repository:
git clone https://gitea.kood.tech/kelvinufiobor/itinerary
cd itinerary
go run . ./input.txt ./output.txt ./airport-lookup.csv

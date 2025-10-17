package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"
)

// ANSI color codes for bonus mode
var (
	bold      = "\033[1m"
	italic    = "\033[3m"
	underline = "\033[4m"
	reset     = "\033[0m"
	cyan      = "\033[36m"
	green     = "\033[32m"
	yellow    = "\033[33m"
	red       = "\033[31m"
	magenta   = "\033[35m"
	useBonus  = false
)

func main() {
	args := os.Args[1:]

	if len(args) == 1 && args[0] == "-h" {
		printUsage()
		return
	}

	if len(args) < 3 || len(args) > 4 {
		printUsage()
		return
	}

	inputPath := args[0]
	outputPath := args[1]
	lookupPath := args[2]

	if len(args) == 4 && args[3] == "--bonus" {
		useBonus = true
	}

	lookup, err := loadAirportLookupDynamic(lookupPath)
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	data, err := os.ReadFile(inputPath)
	if errors.Is(err, os.ErrNotExist) {
		fmt.Println("Input not found")
		return
	}
	text := string(data)

	text = replaceAirports(text, lookup)
	text = formatDateTimes(text)
	text = addTravelEmojis(text)
	text = trimWhitespace(text)

	plainText := removeANSI(removeEmojis(text))

	err = os.WriteFile(outputPath, []byte(plainText), 0644)
	if err != nil {
		fmt.Println("Error writing output file:", err)
		return
	}

	if useBonus {
		fmt.Println(text)
		printJourneySummary(plainText)
	}
}

func printUsage() {
	fmt.Println("itinerary usage:")
	fmt.Println("go run . ./input.txt ./output.txt ./airport-lookup.csv")
}

func loadAirportLookupDynamic(path string) (map[string]string, error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, errors.New("Airport lookup not found")
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil || len(records) < 2 {
		return nil, errors.New("Airport lookup malformed")
	}

	header := records[0]
	columnIndex := make(map[string]int)
	for i, col := range header {
		columnIndex[strings.TrimSpace(col)] = i
	}

	required := []string{"name", "icao_code", "iata_code"}
	for _, col := range required {
		if _, exists := columnIndex[col]; !exists {
			return nil, errors.New("Airport lookup malformed")
		}
	}

	lookup := make(map[string]string)
	for _, record := range records[1:] {
		name := safeGet(record, columnIndex, "name")
		icao := safeGet(record, columnIndex, "icao_code")
		iata := safeGet(record, columnIndex, "iata_code")

		if name == "" || (icao == "" && iata == "") {
			return nil, errors.New("Airport lookup malformed")
		}

		if icao != "" {
			lookup["##"+icao] = name
		}
		if iata != "" {
			lookup["#"+iata] = name
		}
	}
	return lookup, nil
}

func safeGet(record []string, indexMap map[string]int, key string) string {
	idx, exists := indexMap[key]
	if !exists || idx >= len(record) {
		return ""
	}
	return strings.TrimSpace(record[idx])
}

func replaceAirports(text string, lookup map[string]string) string {
	re := regexp.MustCompile(`(\*{0,1}##[A-Z]{4}|\*{0,1}#[A-Z]{3})`)
	return re.ReplaceAllStringFunc(text, func(code string) string {
		cityMode := strings.HasPrefix(code, "*")
		key := strings.TrimPrefix(code, "*")
		name, ok := lookup[key]
		if !ok {
			return code
		}

		if cityMode {
			name = strings.Split(name, " ")[0]
			if useBonus {
				return fmt.Sprintf("🏙️ %s%s%s%s", underline, bold+green, name, reset)
			}
			return name
		}

		if useBonus {
			return fmt.Sprintf("🌍 %s%s%s%s", underline, cyan, name, reset)
		}
		return name
	})
}

func formatDateTimes(s string) string {
	dataRegexp := regexp.MustCompile(`D\(([^)]+)\)`)
	t12Regexp := regexp.MustCompile(`T12\(([^)]+)\)`)
	t24Regexp := regexp.MustCompile(`T24\(([^)]+)\)`)

	layouts := []string{"2006-01-02T15:04-07:00", "2006-01-02T15:04Z07:00"}

	s = strings.ReplaceAll(s, "−", "-")

	format := func(re *regexp.Regexp, layoutFmt func(time.Time) string, color string, emoji string) {
		s = re.ReplaceAllStringFunc(s, func(data string) string {
			sub := re.FindStringSubmatch(data)
			if len(sub) < 2 {
				return data
			}
			for _, layout := range layouts {
				if parsed, err := time.Parse(layout, sub[1]); err == nil {
					out := layoutFmt(parsed)
					if useBonus {
						out = fmt.Sprintf("%s%s%s%s %s", underline, color, out, reset, emoji)
					}
					return out
				}
			}
			return data
		})
	}

	format(dataRegexp, func(t time.Time) string { return t.Format("02 Jan 2006") }, yellow, "🗓️")
	format(t12Regexp, func(t time.Time) string {
		return fmt.Sprintf("%s (%s%s%s)", t.Format("03:04PM"), italic, t.Format("-07:00"), reset)
	}, red, "🕒")
	format(t24Regexp, func(t time.Time) string {
		return fmt.Sprintf("%s (%s%s%s)", t.Format("15:04"), italic, t.Format("-07:00"), reset)
	}, magenta, "🕒")

	return s
}

func addTravelEmojis(s string) string {
	if !useBonus {
		return s
	}
	re := regexp.MustCompile(`(?i)(from .+? to .+?)`)
	return re.ReplaceAllStringFunc(s, func(match string) string {
		return strings.Replace(match, " to ", " ✈️ to ", 1)
	})
}

func printJourneySummary(s string) {
	re := regexp.MustCompile(`(?i)from\s+(.+?)\s+to\s+(.+?)(?:\s|$)`)
	m := re.FindStringSubmatch(s)

	if len(m) >= 3 {
		from := strings.TrimSpace(m[1])
		to := strings.TrimSpace(m[2])

		fmt.Println()
		fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
		fmt.Println(bold + "🌍  Journey Summary" + reset)
		fmt.Println("✅  You’re flying from " + cyan + from + reset + " to " + green + to + reset + " ✈️")
		fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	}
}

func trimWhitespace(s string) string {
	s = strings.ReplaceAll(s, "\v", "\n")
	s = strings.ReplaceAll(s, "\f", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	re := regexp.MustCompile(`\n{3,}`)
	return re.ReplaceAllString(s, "\n\n")
}

func removeANSI(input string) string {
	re := regexp.MustCompile(`\x1b\[[0-9;]*m`)
	return re.ReplaceAllString(input, "")
}

func removeEmojis(s string) string {
	re := regexp.MustCompile(`[\p{So}\p{Sk}]`)
	return re.ReplaceAllString(s, "")
}

package csv

import (
	"bufio"
	"encoding/base64"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/fantasticmao/csv-to-ical/common"
)

var ErrUpstream = errors.New("upstream csv")

type Event struct {
	Name         string
	Month        int
	Day          int
	Year         int
	CalendarType common.CalendarType
}

func ParseEventFromFile(csvFile string) ([]Event, error) {
	file, err := os.Open(csvFile)
	if err != nil {
		return nil, fmt.Errorf("open csv file %q: %w", csvFile, err)
	}
	defer file.Close()

	events, err := parseEvent(file)
	if err != nil {
		return nil, fmt.Errorf("parse csv file %q: %w", csvFile, err)
	}
	return events, nil
}

func ParseEventFromUrl(csvUrl string) ([]Event, error) {
	resp, err := common.HttpGet(csvUrl)
	if err != nil {
		return nil, fmt.Errorf("%w: fetch csv url %q: %w", ErrUpstream, csvUrl, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: fetch csv url %q: status %s", ErrUpstream, csvUrl, resp.Status)
	}

	events, err := parseEvent(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("parse csv url %q: %w", csvUrl, err)
	}
	return events, nil
}

func ParseEventFromBase64(data string) ([]Event, error) {
	decoded, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return nil, fmt.Errorf("decode base64 csv: %w", err)
	}
	reader := strings.NewReader(string(decoded))
	return parseEvent(reader)
}

func parseEvent(reader io.Reader) ([]Event, error) {
	const bom = "\ufeff"
	buffered := bufio.NewReader(reader)
	if prefix, err := buffered.Peek(len(bom)); err == nil && string(prefix) == bom {
		buffered.Discard(len(bom))
	}
	csvReader := csv.NewReader(buffered)
	csvReader.FieldsPerRecord = -1

	nameIdx, monthIdx, dayIdx, yearIdx, calTypeIdx := -1, -1, -1, -1, -1
	var events []Event
	for i := 0; ; i++ {
		record, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read csv at line %d: %w", i, err)
		}

		if i == 0 {
			for idx, v := range record {
				switch strings.ToLower(v) {
				case "name":
					nameIdx = idx
				case "month":
					monthIdx = idx
				case "day":
					dayIdx = idx
				case "year":
					yearIdx = idx
				case "calendar_type", "calendartype":
					calTypeIdx = idx
				}
			}
			if missing := missingColumns(nameIdx, monthIdx, dayIdx, yearIdx, calTypeIdx); len(missing) > 0 {
				return nil, fmt.Errorf("csv header missing required column: %s", strings.Join(missing, ", "))
			}
			continue
		}

		if !rowHasIndexes(record, nameIdx, monthIdx, dayIdx, yearIdx, calTypeIdx) {
			return nil, fmt.Errorf("csv record at line %d has %d fields", i, len(record))
		}
		event, err := newEvent(record[nameIdx], record[monthIdx], record[dayIdx],
			record[yearIdx], record[calTypeIdx])
		if err != nil {
			return nil, fmt.Errorf("parse csv event at line %d in record %v: %w", i, record, err)
		}
		events = append(events, *event)
	}
	return events, nil
}

func missingColumns(nameIdx, monthIdx, dayIdx, yearIdx, calTypeIdx int) []string {
	var missing []string
	if nameIdx < 0 {
		missing = append(missing, "name")
	}
	if monthIdx < 0 {
		missing = append(missing, "month")
	}
	if dayIdx < 0 {
		missing = append(missing, "day")
	}
	if yearIdx < 0 {
		missing = append(missing, "year")
	}
	if calTypeIdx < 0 {
		missing = append(missing, "calendar_type")
	}
	return missing
}

func rowHasIndexes(record []string, indexes ...int) bool {
	for _, idx := range indexes {
		if idx < 0 || idx >= len(record) {
			return false
		}
	}
	return true
}

func newEvent(name, monthStr, dayStr, yearStr, calTypeStr string) (*Event, error) {
	month, err := strconv.Atoi(monthStr)
	if err != nil {
		return nil, fmt.Errorf("parse month %q: %w", monthStr, err)
	}

	day, err := strconv.Atoi(dayStr)
	if err != nil {
		return nil, fmt.Errorf("parse day %q: %w", dayStr, err)
	}

	var year int
	if strings.TrimSpace(yearStr) == "" {
		year = -1
	} else {
		y, err := strconv.Atoi(yearStr)
		if err != nil {
			return nil, fmt.Errorf("parse year %q: %w", yearStr, err)
		}
		year = y
	}

	calType, err := common.ParseCalendarType(calTypeStr)
	if err != nil {
		return nil, fmt.Errorf("parse calendar type %q: %w", calTypeStr, err)
	}

	return &Event{
		Name:         name,
		Month:        month,
		Day:          day,
		Year:         year,
		CalendarType: calType,
	}, nil
}

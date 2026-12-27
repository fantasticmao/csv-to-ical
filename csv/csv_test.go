package csv

import (
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/fantasticmao/csv-to-ical/common"
	"github.com/stretchr/testify/assert"
)

func TestParseEventFromFile(t *testing.T) {
	events, err := ParseEventFromFile("testdata/calendar_test.csv")
	assert.Nil(t, err)
	assert.NotNil(t, events)

	validate(t, events)
}

func TestParseEventWithUTF8BOM(t *testing.T) {
	for _, header := range []string{"name", "\"Name\""} {
		content := "\ufeff" + header + ",month,day,year,calendar_type\r\n\ufeffTom,1,1,2000,solar\r\n"
		events, err := ParseEventFromFile(writeCSV(t, content))
		assert.NoError(t, err)
		if assert.Len(t, events, 1) {
			assert.Equal(t, "\ufeffTom", events[0].Name)
		}
	}
}

func TestParseEventFromUrl(t *testing.T) {
	events, err := ParseEventFromUrl("https://raw.githubusercontent.com/fantasticmao/csv-to-ical/main/csv/testdata/calendar_test.csv")
	assert.Nil(t, err)
	assert.NotNil(t, events)

	validate(t, events)
}

func TestParseEventFromBase64(t *testing.T) {
	data, err := os.ReadFile("testdata/calendar_test.csv")
	assert.Nil(t, err)

	encoded := base64.StdEncoding.EncodeToString(data)
	events, err := ParseEventFromBase64(encoded)
	assert.Nil(t, err)
	assert.NotNil(t, events)

	validate(t, events)
}

func validate(t *testing.T, events []Event) {
	assert.Equal(t, "小明的毕业纪念日", events[0].Name)
	assert.Equal(t, 6, events[0].Month)
	assert.Equal(t, 1, events[0].Day)
	assert.Equal(t, 2022, events[0].Year)
	assert.Equal(t, common.Solar, events[0].CalendarType)

	assert.Equal(t, "世界人口日", events[1].Name)
	assert.Equal(t, 7, events[1].Month)
	assert.Equal(t, 11, events[1].Day)
	assert.Equal(t, -1, events[1].Year)
	assert.Equal(t, common.Solar, events[1].CalendarType)

	assert.Equal(t, "小明的结婚纪念日", events[2].Name)
	assert.Equal(t, 8, events[2].Month)
	assert.Equal(t, 1, events[2].Day)
	assert.Equal(t, 2023, events[2].Year)
	assert.Equal(t, common.Lunar, events[2].CalendarType)

	assert.Equal(t, "中秋节", events[3].Name)
	assert.Equal(t, 8, events[3].Month)
	assert.Equal(t, 15, events[3].Day)
	assert.Equal(t, -1, events[3].Year)
	assert.Equal(t, common.Lunar, events[3].CalendarType)

	assert.Equal(t, "小明", events[4].Name)
	assert.Equal(t, 9, events[4].Month)
	assert.Equal(t, 1, events[4].Day)
	assert.Equal(t, 2000, events[4].Year)
	assert.Equal(t, common.BirthdaySolar, events[4].CalendarType)

	assert.Equal(t, "小明朋友", events[5].Name)
	assert.Equal(t, 10, events[5].Month)
	assert.Equal(t, 1, events[5].Day)
	assert.Equal(t, -1, events[5].Year)
	assert.Equal(t, common.BirthdaySolar, events[5].CalendarType)

	assert.Equal(t, "小明爷爷", events[6].Name)
	assert.Equal(t, 11, events[6].Month)
	assert.Equal(t, 1, events[6].Day)
	assert.Equal(t, 1955, events[6].Year)
	assert.Equal(t, common.BirthdayLunar, events[6].CalendarType)

	assert.Equal(t, "小明奶奶", events[7].Name)
	assert.Equal(t, 12, events[7].Month)
	assert.Equal(t, 1, events[7].Day)
	assert.Equal(t, -1, events[7].Year)
	assert.Equal(t, common.BirthdayLunar, events[7].CalendarType)
}

func TestParseEventInvalidCalendarType(t *testing.T) {
	path := writeCSV(t, "name,month,day,year,calendar_type\nTom,1,1,2000,not_a_type\n")
	_, err := ParseEventFromFile(path)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "line 1")
	assert.Contains(t, leafError(err).Error(), "unsupported calendar type")
}

func TestParseEventMissingColumn(t *testing.T) {
	path := writeCSV(t, "name,month,day,year\nTom,1,1,2000\n")
	_, err := ParseEventFromFile(path)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "calendar_type")
}

func TestParseEventShortRecord(t *testing.T) {
	path := writeCSV(t, "name,month,day,year,calendar_type\nTom,1\n")
	_, err := ParseEventFromFile(path)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "line 1")
}

func TestParseEventFromUrlUpstreamStatus(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(upstream.Close)

	_, err := ParseEventFromUrl(upstream.URL)
	assert.ErrorIs(t, err, ErrUpstream)
}

func writeCSV(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "events.csv")
	assert.Nil(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

func leafError(err error) error {
	for {
		next := errors.Unwrap(err)
		if next == nil {
			return err
		}
		err = next
	}
}

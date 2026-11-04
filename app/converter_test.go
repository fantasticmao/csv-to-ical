package app

import (
	"testing"

	"github.com/fantasticmao/csv-to-ical/common"
	"github.com/fantasticmao/csv-to-ical/csv"
	"github.com/stretchr/testify/assert"
)

func TestCsvToIcalBirthdayLanguageError(t *testing.T) {
	event := csv.Event{
		Name:         "Tom",
		Month:        1,
		Day:          1,
		Year:         2000,
		CalendarType: common.BirthdaySolar,
	}
	components, err := csvToIcal(event, common.Language("fr"), 1, 0, "localhost")
	assert.Nil(t, components)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "render summary template")
	for _, component := range components {
		assert.NotContains(t, component.Summary, "render summary template")
	}
}

func TestCsvToIcalUnknownCalendarType(t *testing.T) {
	event := csv.Event{
		Name:         "Tom",
		Month:        1,
		Day:          1,
		CalendarType: "weird",
	}
	components, err := csvToIcal(event, common.En, 1, 0, "localhost")
	assert.Nil(t, components)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported calendar type")
}

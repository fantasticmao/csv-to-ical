package common

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseConfig(t *testing.T) {
	config, err := ParseConfig("testdata/config_test.yaml")
	assert.NotNil(t, config)
	assert.Nil(t, err)

	assert.Equal(t, "127.0.0.1:7788", config.BindAddress)

	assert.Equal(t, 5000, config.HttpClient.Timeout)
	assert.Equal(t, "http://127.0.0.1:7890", config.HttpClient.Proxy)

	assert.Equal(t, "testdata/calendar_test.csv", config.CsvProviders["foo"].File)
	assert.Equal(t, "zh_cn", config.CsvProviders["foo"].Language)
	assert.Equal(t, 2, config.CsvProviders["foo"].RecurCnt)
	assert.Equal(t, 0, config.CsvProviders["foo"].BackCnt)

	assert.Equal(t, "https://raw.githubusercontent.com/fantasticmao/csv-to-ical/main/csv/testdata/calendar_test.csv", config.CsvProviders["bar"].Url)
	assert.Equal(t, "en", config.CsvProviders["bar"].Language)
	assert.Equal(t, 3, config.CsvProviders["bar"].RecurCnt)
	assert.Equal(t, 1, config.CsvProviders["bar"].BackCnt)
}

func TestParseConfigInvalidProxy(t *testing.T) {
	path := writeConfig(t, "http-client:\n  proxy: \"127.0.0.1:7890\"\n")
	_, err := ParseConfig(path)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "parse http proxy")
}

func TestParseConfigInvalidLanguage(t *testing.T) {
	path := writeConfig(t, "csv-providers:\n  foo:\n    file: events.csv\n    language: fr\n")
	_, err := ParseConfig(path)
	assert.Error(t, err)
	assert.True(t, errorChainContains(err, "unsupported language"))
}

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	assert.Nil(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

func errorChainContains(err error, text string) bool {
	for err != nil {
		if strings.Contains(err.Error(), text) {
			return true
		}
		err = errors.Unwrap(err)
	}
	return false
}

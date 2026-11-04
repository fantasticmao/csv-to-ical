package app

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"path"
	"runtime"
	"strconv"

	"github.com/fantasticmao/csv-to-ical/common"
	"github.com/fantasticmao/csv-to-ical/csv"
	"github.com/fantasticmao/csv-to-ical/ical"
	"github.com/gin-gonic/gin"
)

func HomeHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.String(http.StatusOK, `If you see this message, the %v server is running properly.

You can visit /version to see the version information.
You can visit /remote?url={csv_url} to convert remote CSV to iCal format.
You can visit /local/{csv_provider} to convert local CSV to iCal format.

For more information, please visit <https://github.com/fantasticmao/csv-to-ical>.
`, common.Name)
	}
}

func VersionHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.String(http.StatusOK, "%v %v %v-%v with %v built on commit %v at %v\n",
			common.Name, common.Version, runtime.GOOS, runtime.GOARCH, runtime.Version(),
			common.CommitHash, common.BuildTime)
	}
}

func RemoteHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		url := c.Query("url")
		base64 := c.Query("base64")
		if url == "" && base64 == "" {
			writeError(c, http.StatusBadRequest, "query param: url or base64 is required", nil)
			return
		}

		languageParam := c.DefaultQuery("lang", string(common.En))
		language, err := common.ParseLanguage(languageParam)
		if err != nil {
			writeError(c, http.StatusBadRequest, fmt.Sprintf("query param: lang error: %v", err), err)
			return
		}

		recurCntParam := c.DefaultQuery("recurCnt", "3")
		recurCnt, err := strconv.Atoi(recurCntParam)
		if err != nil {
			writeError(c, http.StatusBadRequest, fmt.Sprintf("query param: recurCnt error: %v", err), err)
			return
		} else if recurCnt < 0 {
			writeError(c, http.StatusBadRequest, "query param: recurCnt cannot be negative", nil)
			return
		} else if recurCnt > 5 {
			writeError(c, http.StatusBadRequest, "query param: recurCnt cannot be greater than 5", nil)
			return
		}

		backCntParam := c.DefaultQuery("backCnt", "1")
		backCnt, err := strconv.Atoi(backCntParam)
		if err != nil {
			writeError(c, http.StatusBadRequest, fmt.Sprintf("query param: backCnt error: %v", err), err)
			return
		} else if backCnt < 0 {
			writeError(c, http.StatusBadRequest, "query param: backCnt cannot be negative", nil)
			return
		} else if backCnt > 3 {
			writeError(c, http.StatusBadRequest, "query param: backCnt cannot be greater than 3", nil)
			return
		}

		var events []csv.Event
		if url != "" {
			e, err := csv.ParseEventFromUrl(url)
			if err != nil {
				writeCSVError(c, err)
				return
			}
			events = e
		} else if base64 != "" {
			e, err := csv.ParseEventFromBase64(base64)
			if err != nil {
				writeError(c, http.StatusBadRequest, err.Error(), err)
				return
			}
			events = e
		}

		writeCalendar(c, events, language, recurCnt, backCnt)
	}
}

func LocalHandler(configDir string, provider common.CsvProvider) (gin.HandlerFunc, error) {
	language, err := common.ParseLanguage(provider.Language)
	if err != nil {
		return nil, fmt.Errorf("language for csv provider: %w", err)
	}

	var events []csv.Event
	if provider.File != "" {
		e, err := csv.ParseEventFromFile(path.Join(configDir, provider.File))
		if err != nil {
			return nil, err
		}
		events = e
	}
	if provider.Url != "" {
		e, err := csv.ParseEventFromUrl(provider.Url)
		if err != nil {
			return nil, err
		}
		events = e
	}

	return func(c *gin.Context) {
		writeCalendar(c, events, language, provider.RecurCnt, provider.BackCnt)
	}, nil
}

func writeCalendar(c *gin.Context, events []csv.Event, language common.Language, recurCnt, backCnt int) {
	var components []ical.ComponentEvent
	for _, event := range events {
		cmpEvents, err := csvToIcal(event, language, recurCnt, backCnt, c.Request.Host)
		if err != nil {
			writeError(c, http.StatusInternalServerError, "internal server error", err)
			return
		}
		components = append(components, cmpEvents...)
	}

	response, err := ical.NewObject(components).Transform()
	if err != nil {
		writeError(c, http.StatusInternalServerError, "internal server error", err)
		return
	}
	c.String(http.StatusOK, response)
}

func writeCSVError(c *gin.Context, err error) {
	if errors.Is(err, csv.ErrUpstream) {
		writeError(c, http.StatusBadGateway, "fetch csv failed", err)
		return
	}
	writeError(c, http.StatusBadRequest, err.Error(), err)
}

func writeError(c *gin.Context, status int, public string, err error) {
	logged := err
	if logged == nil {
		logged = errors.New(public)
	}
	if status >= http.StatusInternalServerError {
		slog.Error("http request failed", "method", c.Request.Method, "path", c.Request.URL.Path, "err", logged)
	} else {
		slog.Info("http request failed", "method", c.Request.Method, "path", c.Request.URL.Path, "err", logged)
	}
	c.String(status, public)
}

func csvToIcal(event csv.Event, language common.Language, recurCnt, backCnt int, host string) ([]ical.ComponentEvent, error) {
	switch event.CalendarType {
	case common.Solar:
		return convertForSolar(event, language, recurCnt, backCnt, host)
	case common.Lunar:
		return convertForLunar(event, language, recurCnt, backCnt, host)
	case common.BirthdaySolar:
		return convertForBirthdaySolar(event, language, recurCnt, backCnt, host)
	case common.BirthdayLunar:
		return convertForBirthdayLunar(event, language, recurCnt, backCnt, host)
	default:
		return nil, fmt.Errorf("unsupported calendar type: %q", event.CalendarType)
	}
}

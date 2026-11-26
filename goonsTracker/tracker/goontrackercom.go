package tracker

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

func ParserGoonTracker() ([]SpotInfo, error) {
	var spots []SpotInfo
	resp, err := httpClient.Get("https://www.goon-tracker.com")
	if err != nil {
		return nil, fmt.Errorf("error 1: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("error 2: %w", resp.StatusCode)
	}
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("pars err: %w", err)
	}
	doc.Find("div.table-container table tbody tr").Each(func(i int, s *goquery.Selection) {
		tds := s.Find("td")
		if tds.Length() < 3 {
			return
		}
		mapName := strings.TrimSpace(tds.Eq(0).Text())
		timeStr := strings.TrimSpace(tds.Eq(1).Text())
		reporter := strings.TrimSpace(tds.Eq(2).Text())

		parsTime, err := time.Parse("2006-01-02 15:04:05", timeStr)
		if err != nil {
			parsTime = time.Now()
		}

		spots = append(spots, SpotInfo{
			Source:  "Goon-Tracker",
			Map:     mapName,
			RepWhen: parsTime,
			RepBy:   reporter,
			ModGame: "no data",
		})
	})

	return spots, nil
}

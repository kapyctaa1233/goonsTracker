package tracker

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

func ParserGoonTracker() ([]SpotInfo, error) {
	resp, err := httpClient.Get("https://www.goon-tracker.com")
	if err != nil {
		return nil, fmt.Errorf("error 1 GTC: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("error 2 GTC: %d", resp.StatusCode)
	}
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("pars in GTC: %w", err)
	}
	row := doc.Find("div.table-container table tbody tr").First()
	if row.Length() == 0 {
		return nil, fmt.Errorf("rows in GTC")
	}
	tds := row.Find("td")
	if tds.Length() < 3 {
		return nil, fmt.Errorf("rows in GTC")
	}
	mapName := strings.TrimSpace(tds.Eq(0).Text())
	timeStr := strings.TrimSpace(tds.Eq(1).Text())
	reporter := strings.TrimSpace(tds.Eq(2).Text())

	pst := time.FixedZone("PST", -8*3600)
	parsTime, err := time.ParseInLocation("2006-01-02 15:04:05", timeStr, pst)
	if err != nil {
		return nil, fmt.Errorf("error pars time: %w", err)
	}

	spot := SpotInfo{
		Source:  "GoonTracker",
		Map:     mapName,
		RepWhen: parsTime,
		RepBy:   reporter,
		ModGame: "no data",
	}
	return []SpotInfo{spot}, nil
}

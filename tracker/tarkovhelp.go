package tracker

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

func ParserTarkovHelp() ([]SpotInfo, error) {
	resp, err := httpClient.Get("https://tarkov.help/en/goons")
	if err != nil {
		return nil, fmt.Errorf("error 1 in TH: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("error 2 in TH: %d", resp.StatusCode)
	}
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error pars in TH: %w", err)
	}
	card := doc.Find(`div[class*="GoonsHero_infoCard"]`).First()
	if card.Length() == 0 {
		return nil, fmt.Errorf("main card not found")
	}

	mapName := strings.TrimSpace(card.Find(`h2[class*="GoonsHero_mapName"]`).Text())
	rawTime := strings.TrimSpace(card.Find(`div[class*="GoonsHero_mapTime"]`).Text())
	rawReporter := strings.TrimSpace(card.Find(`div[class*="GoonsHero_reporter"]`).Text())

	if len(rawTime) < 5 {
		return nil, fmt.Errorf("rawTime TH: %q", rawTime)
	}
	timeStr := rawTime[:5]

	msk := time.FixedZone("MSK", 3*3600)
	ttt := time.Now().In(msk)
	t, err := time.ParseInLocation("15:04", timeStr, msk)
	if err != nil {
		return nil, fmt.Errorf("error parsTime TH: %w", err)
	}
	parsTime := time.Date(ttt.Year(), ttt.Month(), ttt.Day(), t.Hour(), t.Minute(), 0, 0, time.FixedZone("MSK", 3*3600))
	if parsTime.After(ttt.Add(5 * time.Minute)) {
		parsTime = parsTime.AddDate(0, 0, -1)
	}
	reporter := rawReporter
	modgame := "no data"
	if idx := strings.LastIndex(rawReporter, "("); idx != -1 {
		reporter = strings.TrimSpace(rawReporter[:idx])
		modgame = strings.Trim(rawReporter[idx:], "() ")
	}

	spot := SpotInfo{
		Source:  "TarkovHelp",
		Map:     mapName,
		RepWhen: parsTime,
		RepBy:   reporter,
		ModGame: modgame,
	}
	return []SpotInfo{spot}, nil
}

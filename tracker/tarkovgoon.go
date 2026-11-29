package tracker

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type nextDataResponse struct {
	Props struct {
		PageProps struct {
			Trackings []struct {
				Username    string `json:"username"`
				CurrentDate string `json:"currentDate"`
				Map         struct {
					Name string `json:"name"`
				} `json:"map"`
			} `json:"trackings"`
		} `json:"pageProps"`
	} `json:"props"`
}

func ParserTarkovGoon() ([]SpotInfo, error) {
	resp, err := httpClient.Get("https://www.tarkov-goon-tracker.com")
	if err != nil {
		return nil, fmt.Errorf("error 1: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("error 2: %d", resp.StatusCode)
	}
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("pars err: %w", err)
	}
	dataJson := doc.Find("#__NEXT_DATA__").Text()
	if dataJson == "" {
		return nil, fmt.Errorf("errornextdata")
	}
	var data nextDataResponse
	if err := json.Unmarshal([]byte(dataJson), &data); err != nil {
		return nil, fmt.Errorf("pars error: %w", err)
	}
	var spots []SpotInfo
	for _, t := range data.Props.PageProps.Trackings {
		if t.CurrentDate == "Invalid Date" {
			continue
		}
		parsTime, err := time.Parse(time.RFC3339, t.CurrentDate)
		if err != nil {
			parsTime = time.Now()
		}
		spots = append(spots, SpotInfo{
			Source:  "Tarkovgoon",
			Map:     t.Map.Name,
			RepBy:   t.Username,
			RepWhen: parsTime,
			ModGame: "no_info",
		})
		if len(spots) == 3 {
			break
		}
	}
	return spots, nil
}

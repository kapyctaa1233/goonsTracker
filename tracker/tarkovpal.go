package tracker

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

var recentTimeRegex = regexp.MustCompile(`var\s+recenttime\s*=\s*'([^']+)'`)

type TarkovPalAPIResponse struct {
	CurrentMap    []string `json:"Current Map"`
	Server        []string `json:"Server"`
	Location      []string `json:"Location"`
	Time          []string `json:"Time"`
	TimeSubmitted []string `json:"TimeSubmitted"`
	Report        []string `json:"Report"`
}

func firstCardParser() (string, error) {
	resp, err := httpClient.Get("https://tarkovpal.com/home")
	if err != nil {
		return "", fmt.Errorf("error 1: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("error 2: %d", resp.StatusCode)
	}
	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return "", fmt.Errorf("pars err: %w", err)
	}
	card := doc.Find(".cardv2top").First()
	if card.Length() == 0 {
		return "", fmt.Errorf("DNF")
	}
	htmlfff, _ := card.Html()
	matches := recentTimeRegex.FindStringSubmatch(htmlfff)
	if len(matches) < 2 {
		return "", fmt.Errorf("time not found")
	}
	mins := strings.TrimSpace(matches[1])
	minsInt, err := strconv.Atoi(mins)
	if err != nil {
		return "", fmt.Errorf("invalid minutes value: %w", err)
	}
	isPvP := false
	doc.Find("p").EachWithBreak(func(i int, s *goquery.Selection) bool {
		text := strings.TrimSpace(s.Text())
		if text == "PvP" {
			isPvP = true
			return false
		}
		if text == "PvE" {
			isPvP = false
			return false
		}
		return true
	})
	if !isPvP {
		return "", fmt.Errorf("not pvp")
	}
	repTime := time.Now().Add(-time.Duration(minsInt) * time.Minute).Format("January 2, 2006, 3:04 pm")
	return repTime, nil
}

func parserTarkovPal() (*TarkovPalAPIResponse, error) {
	resp, err := httpClient.Get("https://tarkovpal.com/home/api")
	if err != nil {
		return nil, fmt.Errorf("error 1: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("error 2: %d", resp.StatusCode)
	}
	var data TarkovPalAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("decode error: %w", err)
	}
	return &data, nil
}

func between() ([]SpotInfo, error) {
	repTime, err := firstCardParser()
	if err != nil {
		return nil, fmt.Errorf("in between", err)
	}
	apiData, err := parserTarkovPal()
	if err != nil {
		return nil, fmt.Errorf("apiData error", err)
	}
	apiTime := strings.TrimSpace(apiData.TimeSubmitted[0])
	if repTime != apiTime {
		return nil, fmt.Errorf("dif time: %s vs %s", repTime, apiTime)
	}
	return nil, nil
}

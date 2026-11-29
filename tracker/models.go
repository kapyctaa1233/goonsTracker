package tracker

import (
	"net/http"
	"time"
)

type SpotInfo struct {
	Source  string
	Map     string
	RepBy   string
	RepWhen time.Time
	ModGame string
}

var httpClient = &http.Client{
	Timeout: 10 * time.Second,
}

package main

import (
	"fmt"
	"log"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/kapyctaa1233/goonsTracker/tracker"
)

const z = `
   ______ ____   ____   _   __ _____
  / ____// __ \ / __ \ / | / // ___/
 / / __ / / / // / / //  |/ / \__ \ 
/ /_/ // /_/ // /_/ // /|  / ___/ / 
\____/ \____/ \____//_/ |_/ /____/`

func main() {
	fmt.Println(z)

	parsers := []func() ([]tracker.SpotInfo, error){
		tracker.ParserGoonTracker,
		tracker.ParserTarkovGoon,
		tracker.ParserTarkovHelp,
	}

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		allSpots []tracker.SpotInfo
	)

	for _, parse := range parsers {
		wg.Add(1)
		go func(fn func() ([]tracker.SpotInfo, error)) {
			defer wg.Done()

			spots, err := fn()
			if err != nil {
				log.Printf("Error in main: %v", err)
				return
			}

			mu.Lock()
			allSpots = append(allSpots, spots...)
			mu.Unlock()
		}(parse)
	}
	wg.Wait()

	sort.Slice(allSpots, func(i, j int) bool {
		return allSpots[i].RepWhen.After(allSpots[j].RepWhen)
	})

	if len(allSpots) > 3 {
		allSpots = allSpots[:3]
	}

	for _, s := range allSpots {
		ago := time.Since(s.RepWhen).Round(time.Minute)
		ago2 := strings.TrimSuffix(ago.String(), "0s")
		localTime := s.RepWhen.Local().Format("15:04 (02.01)")

		fmt.Printf("%-11s | %-12s | %s (%v назад) | %-7s | by %s\n",
			s.Source,
			s.Map,
			localTime,
			ago2,
			s.ModGame,
			s.RepBy,
		)
	}
}

package main

import (
	"fmt"
	"log"

	"github.com/kapyctaa1233/goonsTracker/tracker"
)

func main() {
	spots, err := tracker.ParserTarkovGoon()
	if err != nil {
		log.Fatal(err)
	}
	spots2, err := tracker.ParserGoonTracker()
	if err != nil {
		log.Fatal(err)
	}

	for i, spot := range spots {
		fmt.Printf("#%d [%s]\n", i+1, spot.Source)
		fmt.Printf("  Map:    %s\n", spot.Map)
		fmt.Printf("  RepBy:  %s\n", spot.RepBy)
		fmt.Printf("  Time:    %s\n", spot.RepWhen)
		fmt.Printf("  ModGame: %s\n\n", spot.ModGame)
	}

	for i, spot := range spots2 {
		fmt.Printf("#%d [%s]\n", i+1, spot.Source)
		fmt.Printf("  Map:    %s\n", spot.Map)
		fmt.Printf("  RepBy:  %s\n", spot.RepBy)
		fmt.Printf("  Time:    %s\n", spot.RepWhen)
		fmt.Printf("  ModGame: %s\n\n", spot.ModGame)
	}
}

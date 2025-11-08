package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/tyler180/fantasy-football-trends/pkg/trend"
	"github.com/tyler180/nfl-data-go/pkg/nflreadgo"
)

func main() {
	season := flag.Int("season", 2025, "season (e.g., 2025)")
	weeksCSV := flag.String("weeks", "4,5,6,7,8", "comma-separated weeks")
	mode := flag.String("mode", "slope", "trend mode: slope|strict")
	minSlope := flag.Float64("min-slope", 0.75, "min slope in pct-pts/week (slope mode)")
	flag.Parse()
	playerIDs := flag.Args()
	if len(playerIDs) == 0 {
		log.Fatal("usage: snaptrends [flags] <playerID> [playerID...]")
	}

	weeks := parseWeeks(*weeksCSV)

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	res, err := trend.Run(ctx, trend.Request{
		Season:    *season,
		Weeks:     weeks,
		PlayerIDs: playerIDs,
		Mode:      trend.Mode(*mode),
		MinSlope:  *minSlope,
		Options: []nflreadgo.Option{
			nflreadgo.WithCache(nflreadgo.CacheFS, "~/.cache/nflreadgo", 6*time.Hour),
			nflreadgo.WithTimeout(45 * time.Second),
			nflreadgo.WithUserAgent("snaptrends/0.1 (+github.com/your/repo)"),
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	enc := json.NewEncoder(stdout{})
	enc.SetIndent("", "  ")
	_ = enc.Encode(res)
}

// tiny helpers

func parseWeeks(s string) []int {
	var out []int
	n := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == ',' {
			if n > 0 {
				out = append(out, n)
			}
			n = 0
			continue
		}
		if s[i] >= '0' && s[i] <= '9' {
			n = n*10 + int(s[i]-'0')
		}
	}
	return out
}

type stdout struct{}

func (stdout) Write(p []byte) (int, error) { return fmt.Print(string(p)) }

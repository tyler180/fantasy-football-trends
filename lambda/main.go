package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/tyler180/nfl-data-go/pkg/nflreadgo"
)

type Event struct {
	Season    int      `json:"season"`
	Weeks     []int    `json:"weeks"`
	PlayerIDs []string `json:"player_ids"`
	Mode      string   `json:"mode"`      // "slope" or "strict"
	MinSlope  float64  `json:"min_slope"` // pct-pts/week
}

type PlayerResult struct {
	PlayerID string    `json:"player_id"`
	Series   []float64 `json:"series"`
	Slope    float64   `json:"slope,omitempty"`
	TrendUp  bool      `json:"trend_up"`
}

type Response struct {
	Season  int            `json:"season"`
	Weeks   []int          `json:"weeks"`
	Results []PlayerResult `json:"results"`
}

func Handle(ctx context.Context, ev Event) (Response, error) {
	if ev.Season == 0 {
		ev.Season = nflreadgo.GetCurrentSeason()
	}
	if len(ev.Weeks) == 0 {
		ev.Weeks = []int{5, 6, 7, 8, 9}
	}
	sel := []nflreadgo.SeasonWeeks{{Season: ev.Season, Weeks: ev.Weeks}}

	rows, err := nflreadgo.LoadSnapCounts(
		ctx,
		sel,
		nflreadgo.WithCache(nflreadgo.CacheFS, "/tmp/nflcache", 6*time.Hour),
		nflreadgo.WithTimeout(30*time.Second),
		nflreadgo.WithUserAgent("snaptrends-lambda/0.1"),
	)
	if err != nil {
		return Response{}, err
	}

	// index player->week->pct
	per := map[string]map[int]float64{}
	for _, id := range ev.PlayerIDs {
		per[id] = map[int]float64{}
	}
	for _, r := range rows {
		if _, ok := per[r.PlayerID]; ok {
			per[r.PlayerID][r.Week] = r.SnapPct
		}
	}

	resp := Response{Season: ev.Season, Weeks: ev.Weeks}
	for _, id := range ev.PlayerIDs {
		series := make([]float64, len(ev.Weeks))
		for i, w := range ev.Weeks {
			series[i] = per[id][w]
		}
		pr := PlayerResult{PlayerID: id, Series: series}
		if ev.Mode == "strict" {
			pr.TrendUp = strictlyIncreasing(series)
		} else {
			pr.Slope = slope(series)
			min := ev.MinSlope
			if min == 0 {
				min = 0.5
			}
			pr.TrendUp = pr.Slope >= min
		}
		resp.Results = append(resp.Results, pr)
	}
	return resp, nil
}

func main() {
	// dev-friendly local runner
	if os.Getenv("LOCAL_JSON") != "" {
		var ev Event
		_ = json.Unmarshal([]byte(os.Getenv("LOCAL_JSON")), &ev)
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		out, err := Handle(ctx, ev)
		if err != nil {
			log.Fatal(err)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(out)
		return
	}
	lambda.Start(Handle)
}

// math helpers
func strictlyIncreasing(xs []float64) bool {
	if len(xs) < 2 {
		return false
	}
	for i := 1; i < len(xs); i++ {
		if !(xs[i] > xs[i-1]) {
			return false
		}
	}
	return true
}
func slope(y []float64) float64 {
	n := float64(len(y))
	if n < 2 {
		return 0
	}
	var sx, sy, sxy, sxx float64
	for i, v := range y {
		x := float64(i)
		sx += x
		sy += v
		sxy += x * v
		sxx += x * x
	}
	den := n*sxx - sx*sx
	if den == 0 {
		return 0
	}
	return (n*sxy - sx*sy) / den
}

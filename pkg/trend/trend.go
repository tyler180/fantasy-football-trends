package trend

import (
	"context"
	"sort"

	"github.com/tyler180/nfl-data-go/pkg/nflreadgo"
)

type Mode string

const (
	Strict Mode = "strict"
	Slope  Mode = "slope"
)

type Request struct {
	Season    int
	Weeks     []int              // e.g., []int{4,5,6,7,8}
	PlayerIDs []string           // GSIS IDs
	Mode      Mode               // "strict" or "slope"
	MinSlope  float64            // pct-points/week threshold (for slope mode)
	Options   []nflreadgo.Option // WithCache, WithTimeout, etc.
}

type PlayerResult struct {
	PlayerID string
	Series   []float64 // aligned to Request.Weeks (missing -> 0)
	Slope    float64
	TrendUp  bool
}

type Result struct {
	Season  int
	Weeks   []int
	Players []PlayerResult
}

func Run(ctx context.Context, req Request) (Result, error) {
	if req.Season == 0 {
		req.Season = nflreadgo.GetCurrentSeason()
	}
	sort.Ints(req.Weeks)

	// load snap counts for just the season+weeks we care about
	sel := []nflreadgo.SeasonWeeks{{Season: req.Season, Weeks: req.Weeks}}
	rows, err := nflreadgo.LoadSnapCounts(ctx, sel, req.Options...)
	if err != nil {
		return Result{}, err
	}

	// build map: player -> week -> pct
	perPlayer := make(map[string]map[int]float64, len(req.PlayerIDs))
	for _, id := range req.PlayerIDs {
		perPlayer[id] = make(map[int]float64, len(req.Weeks))
	}
	for _, r := range rows {
		if _, ok := perPlayer[r.PlayerID]; ok {
			perPlayer[r.PlayerID][r.Week] = r.SnapPct
		}
	}

	// assemble ordered series & compute trends
	out := Result{Season: req.Season, Weeks: append([]int(nil), req.Weeks...)}
	for _, id := range req.PlayerIDs {
		wmap := perPlayer[id]
		series := make([]float64, len(req.Weeks))
		for i, w := range req.Weeks {
			series[i] = wmap[w] // zero if missing
		}
		pr := PlayerResult{
			PlayerID: id,
			Series:   series,
		}
		switch req.Mode {
		case Strict:
			pr.TrendUp = strictlyIncreasing(series)
		default: // Slope
			pr.Slope = linearRegressionSlope(series)
			min := req.MinSlope
			if min == 0 {
				min = 0.5
			}
			pr.TrendUp = pr.Slope >= min
		}
		out.Players = append(out.Players, pr)
	}
	return out, nil
}

// helpers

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

func linearRegressionSlope(y []float64) float64 {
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

package includeadapter

import (
	"context"
	"os"
	"sort"
	"time"
)

// GetRecentSnapPercentages returns the last `weeks` percentages (0..100) for a player,
// in chronological order (oldest -> newest). If fewer weeks exist, return what you have.
//
// This implementation assumes the include package exposes either:
//
//	A) weekly raw snaps and team snaps (we compute %), or
//	B) weekly snap % outright.
//
// Wire whichever path matches your repo by keeping the block that compiles.
func GetRecentSnapPercentages(ctx context.Context, playerID string, season int, weeks int) ([]float64, error) {
	type row struct {
		Week int
		Pct  float64
		Date time.Time
	}
	rows := make([]row, 0, weeks+8)

	// Optional: a data root or S3 URL, if your include package needs one.
	dataRoot := os.Getenv("NFL_DATA_ROOT") // e.g., "/var/task/data" or "s3://bucket/prefix"
	_ = dataRoot

	// -------------------- PATH A: compute % from snaps --------------------
	// If your include exposes weekly participation with player/team snaps, prefer this:
	// parts, err := inc.LoadWeeklyParticipation(ctx,
	//     inc.WithSeason(season),
	//     inc.WithPlayerIDs(playerID),
	//     inc.WithDataRoot(dataRoot), // if applicable (ok to remove if not used)
	// )
	// if err != nil {
	//     return nil, err
	// }
	// for _, r := range parts {
	//     if r.PlayerID != playerID || r.Season != season {
	//         continue
	//     }
	//     // Adjust field names to your structs:
	//     teamSnaps := r.TeamOffenseSnaps
	//     playerSnaps := r.OffenseSnaps
	//     if teamSnaps <= 0 {
	//         continue
	//     }
	//     pct := float64(playerSnaps) / float64(teamSnaps) * 100.0
	//     rows = append(rows, row{Week: r.Week, Pct: pct, Date: r.GameDate})
	// }

	// -------------------- PATH B: directly use weekly % --------------------
	// If your include already provides weekly snap %:
	// wk, err := inc.LoadWeeklySnapShare(ctx,
	//     inc.WithSeason(season),
	//     inc.WithPlayerIDs(playerID),
	//     inc.WithDataRoot(dataRoot),
	// )
	// if err != nil {
	//     return nil, err
	// }
	// for _, r := range wk {
	//     if r.PlayerID != playerID || r.Season != season {
	//         continue
	//     }
	//     // Adjust 'SnapPct' / 'SnapSharePct' field name and 'GameDate' if needed.
	//     rows = append(rows, row{Week: r.Week, Pct: r.SnapPct, Date: r.GameDate})
	// }

	// NOTE: Keep exactly one of the PATH blocks above (A or B) and delete the other.
	// Replace field names to match your include structs.

	// sort by real chronology if present; else by week
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Date.IsZero() || rows[j].Date.IsZero() {
			return rows[i].Week < rows[j].Week
		}
		return rows[i].Date.Before(rows[j].Date)
	})

	// keep trailing N weeks
	if weeks > 0 && len(rows) > weeks {
		rows = rows[len(rows)-weeks:]
	}

	out := make([]float64, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Pct)
	}
	return out, nil
}

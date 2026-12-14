package main

import "slices"

// choose assumes a validated request. Each entry can be performed once.
func choose(q Request) Plan {
	type score struct{ priority, seconds int }
	best := make([]score, q.Limit+1)
	take := make([][]bool, len(q.Songs))
	for i, s := range q.Songs {
		take[i] = make([]bool, q.Limit+1)
		// Descending budgets prevent using this song twice in the same pass.
		for b := q.Limit; b >= s.Seconds; b-- {
			prev := best[b-s.Seconds]
			candidate := score{prev.priority + s.Priority, prev.seconds + s.Seconds}
			current := best[b]
			if candidate.priority > current.priority || (candidate.priority == current.priority && candidate.seconds > current.seconds) {
				best[b] = candidate
				take[i][b] = true
			}
		}
	}
	b := q.Limit
	result := Plan{Songs: []Song{}, Priority: best[b].priority, Seconds: best[b].seconds}
	for i := len(q.Songs) - 1; i >= 0; i-- {
		if take[i][b] {
			result.Songs = append(result.Songs, q.Songs[i])
			b -= q.Songs[i].Seconds
		}
	}
	slices.Reverse(result.Songs)
	return result
}

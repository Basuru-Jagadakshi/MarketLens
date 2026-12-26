package models

import "time"

// AnalyticsFilter selects the jobs an analytics query counts.
type AnalyticsFilter struct {
	// From and To bound meta_data.posted_at; both days are included.
	From, To time.Time
	// JobMarket restricts the query to local or foreign jobs. Nil counts both.
	JobMarket *JobMarket
}

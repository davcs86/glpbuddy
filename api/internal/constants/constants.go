// Package constants holds glpbuddy's limits, caps and durations; request bounds live in the contract instead.
package constants

import "time"

// MaxActiveMedications is how many medications a person may have unarchived at once (design spec 7.1).
const MaxActiveMedications = 8

// DefaultPageSize is a list's page when the request asks for none; the contract caps a page at 200.
const DefaultPageSize = 50

// HomeLatestEntries is how many entries Home lists (design spec 7.4, row 6).
const HomeLatestEntries = 5

// OccurrenceHorizon is how far ahead a schedule's occurrences are materialised (design spec 7.3).
const OccurrenceHorizon = 60 * 24 * time.Hour

// LateDoseThreshold is how far from its due time a dose may settle an occurrence before the late-or-early question
// is asked; strictly more asks (design spec 7.3).
const LateDoseThreshold = 12 * time.Hour

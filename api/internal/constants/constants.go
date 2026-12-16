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

// WeightTrendDays is the weight trend's window: the mean of the daily values in the days ending on each day (design
// spec 9.1).
const WeightTrendDays = 7

// The weight page's ranges, in days ending today (design spec 9.1).
const (
	WeightWeekDays        = 7
	WeightMonthDays       = 30
	WeightThreeMonthsDays = 91
	WeightSixMonthsDays   = 182
)

// MaxWeightSeriesDays caps the weight range "since the start"; a longer one shows its last days.
const MaxWeightSeriesDays = 3660

// HomeWeightChangeDays is the window of Home's second weight change (design spec 7.4, row 4).
const HomeWeightChangeDays = 30

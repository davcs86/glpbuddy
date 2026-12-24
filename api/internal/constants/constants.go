// Package constants holds glpbuddy's limits, caps and durations; request bounds live in the contract instead.
package constants

import "time"

// MaxActiveMedications is how many medications a person may have unarchived at once (design spec 7.1).
const MaxActiveMedications = 8

// DefaultPageSize is a list's page when the request asks for none; the contract caps a page at 200.
const DefaultPageSize = 50

// HomeLatestEntries is how many entries Home lists (design spec 7.4, row 6).
const HomeLatestEntries = 5

// MaxDailyIntakeDays is the longest range GetDailyIntake computes (design spec 6.5).
const MaxDailyIntakeDays = 31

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

// The insights page's ranges, in days ending today (design spec 9.3).
const (
	InsightsThreeMonthsDays = 91
	InsightsSixMonthsDays   = 182
)

// MaxInsightsDays caps an insights range, "since the start" and a custom one.
const MaxInsightsDays = 3660

// MaxInsightsEntries caps the doses, side effects and intakes of one kind an insights call reads; a range holding
// more is refused, never cut short.
const MaxInsightsEntries = 100_000

// MaxExportBytes caps any one export file; MaxExportRows the rows the data export reads. A record over either is
// refused, never cut short.
const (
	MaxExportBytes = 8 << 20
	MaxExportRows  = 100_000
)

// ExportSchemaVersion is the schema_version of the data export.
const ExportSchemaVersion = 1

// MaxPdfRangeDays is the longest range of the clinician PDF, both ends included (design spec 12.2).
const MaxPdfRangeDays = 366

// MaxPdfRowsPerSection caps the rows of one PDF table; a section holding more refuses the PDF, never cuts it short.
const MaxPdfRowsPerSection = 3000

// HomeWeightChangeDays is the window of Home's second weight change (design spec 7.4, row 4).
const HomeWeightChangeDays = 30

// LevelLookBackHalfLives is how many half-lives before a level window's start a dose still contributes; beyond it
// a dose's remainder is below 0.1 % (design spec 8.2).
const LevelLookBackHalfLives = 10

// MaxLevelSamples caps the samples of a level series, HomeLevelSamples those of Home's small chart.
const (
	MaxLevelSamples  = 400
	HomeLevelSamples = 80
)

// MaxLevelDoses caps the doses one curve reads for a window; the newest are kept.
const MaxLevelDoses = 5000

// MaxLevelScan caps how many points the peak, the trough and a planned estimate are read at; they are read from
// the model at an hour's resolution, coarsened for a longer window, never from the samples a chart draws.
const MaxLevelScan = 20000

// The level chart's ranges, in days ending now (design spec 8.3).
const (
	LevelTwoWeeksDays    = 14
	LevelMonthDays       = 30
	LevelThreeMonthsDays = 91
	LevelSixMonthsDays   = 182
)

// MaxLevelSeriesDays caps the level range "All"; a longer history shows its last days.
const MaxLevelSeriesDays = 3660

// LevelSampleSteps are the sample steps a level series may use, ascending (design spec 8.2: a step chosen from the
// range).
var LevelSampleSteps = []time.Duration{time.Hour, 2 * time.Hour, 3 * time.Hour, 6 * time.Hour, 12 * time.Hour,
	24 * time.Hour, 48 * time.Hour, 72 * time.Hour, 168 * time.Hour}

// SideEffectAttributionWindow is how long before a side effect a dose still counts as the one it came "after"
// (design spec 10.2).
const SideEffectAttributionWindow = 7 * 24 * time.Hour

// MaxLevelSideEffects caps the side effects one level read returns; the newest are kept.
const MaxLevelSideEffects = 2000

// PushSendTimeout and NtfySendTimeout bound one outbound request, connection included.
const (
	PushSendTimeout = 10 * time.Second
	NtfySendTimeout = 10 * time.Second
)

// PushJWTLifetime is how long a VAPID token stays valid; RFC 8292 allows at most 24 h.
const PushJWTLifetime = 12 * time.Hour

// OutboundResponseMaxBytes is the most of a push service's or ntfy's answer that is read.
const OutboundResponseMaxBytes = 4096

// MaxPushEndpointLen is the longest push endpoint accepted, the contract's bound on RegisterPushDevice.
const MaxPushEndpointLen = 2048

// The outbound push transport's bounds: idle connections kept, connections per host, response header size.
const (
	OutboundIdleConnTimeout        = 30 * time.Second
	OutboundMaxIdleConnsPerHost    = 1
	OutboundMaxConnsPerHost        = 8
	OutboundMaxResponseHeaderBytes = 8192
)

// MaxPushDevices is how many push devices one person may hold.
const MaxPushDevices = 10

// NtfyTopicRandomLen is the length of the random part of an ntfy topic, after the prefix and a hyphen.
const NtfyTopicRandomLen = 22

// The reminder worker (design spec 11, 13.3): it ticks every ReminderTick and sends a reminder only within
// ReminderWindow of its time; its checks fail after ReminderTickStale without a tick or ReminderUnsentStale unsent.
const (
	ReminderTick        = 30 * time.Second
	ReminderWindow      = 30 * time.Minute
	ReminderTickStale   = 60 * time.Second
	ReminderUnsentStale = 15 * time.Minute
)

// ReminderRetryDelays are the waits after each failed attempt of a delivery; after the last it is failed.
var ReminderRetryDelays = []time.Duration{30 * time.Second, 2 * time.Minute, 10 * time.Minute}

// ReminderSettleTimeout bounds storing an outcome once shutdown began; ReminderSendConcurrency bounds sends in flight.
const (
	ReminderSettleTimeout   = 2 * time.Second
	ReminderSendConcurrency = 4
)

// MaxNtfyTopicPrefixLen is the longest NTFY_TOPIC_PREFIX accepted (design spec 13.3).
const MaxNtfyTopicPrefixLen = 32

// The recap (design spec 12.3) lists at most MaxRecapMedications medications, which guarantees its one-page PDF, the
// last MaxRecapSteps dose steps of each and the RecapTopEffects most logged side effects.
const (
	MaxRecapMedications = 3
	MaxRecapSteps       = 12
	RecapTopEffects     = 5
)

// SubmissionKeyPattern is the form of an Idempotency-Key, the kit's own.
const SubmissionKeyPattern = `^[A-Za-z0-9_-]{22,64}$`

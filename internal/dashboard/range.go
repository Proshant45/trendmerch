package dashboard

import (
	"errors"
	"fmt"
	"time"
)

var ErrInvalidRange = errors.New("invalid dashboard range")

var dhakaLocation = mustLoadDhaka()

func mustLoadDhaka() *time.Location {
	location, err := time.LoadLocation("Asia/Dhaka")
	if err != nil {
		panic(fmt.Sprintf("load Asia/Dhaka timezone: %v", err))
	}
	return location
}

func ResolveRange(key, startDate, endDate string, snapshot time.Time) (Range, error) {
	snapshot = snapshot.UTC()
	localSnapshot := snapshot.In(dhakaLocation)

	switch key {
	case "", Range30Days:
		return calendarRange(Range30Days, 30, localSnapshot), nil
	case Range24Hours:
		start := snapshot.Add(-24 * time.Hour)
		return Range{
			Key:             Range24Hours,
			CurrentStart:    start,
			CurrentEnd:      snapshot,
			ComparisonStart: start.Add(-24 * time.Hour),
			ComparisonEnd:   start,
			Bucket:          "hour",
		}, nil
	case Range7Days:
		return calendarRange(Range7Days, 7, localSnapshot), nil
	case RangeCustom:
		return customRange(startDate, endDate, localSnapshot)
	default:
		return Range{}, ErrInvalidRange
	}
}

func calendarRange(key string, days int, localSnapshot time.Time) Range {
	today := time.Date(localSnapshot.Year(), localSnapshot.Month(), localSnapshot.Day(), 0, 0, 0, 0, dhakaLocation)
	currentStart := today.AddDate(0, 0, -(days - 1))
	comparisonStart := today.AddDate(0, 0, -(days*2 - 1))
	comparisonEnd := localSnapshot.AddDate(0, 0, -days)
	return Range{
		Key:             key,
		CurrentStart:    currentStart.UTC(),
		CurrentEnd:      localSnapshot.UTC(),
		ComparisonStart: comparisonStart.UTC(),
		ComparisonEnd:   comparisonEnd.UTC(),
		Bucket:          "day",
	}
}

func customRange(startDate, endDate string, localSnapshot time.Time) (Range, error) {
	if startDate == "" || endDate == "" {
		return Range{}, ErrInvalidRange
	}
	start, err := time.ParseInLocation("2006-01-02", startDate, dhakaLocation)
	if err != nil {
		return Range{}, ErrInvalidRange
	}
	endDay, err := time.ParseInLocation("2006-01-02", endDate, dhakaLocation)
	if err != nil {
		return Range{}, ErrInvalidRange
	}
	if endDay.Before(start) {
		return Range{}, ErrInvalidRange
	}
	endExclusive := endDay.AddDate(0, 0, 1)
	if endExclusive.After(localSnapshot) {
		endExclusive = localSnapshot
	}
	if !endExclusive.After(start) || endDay.Sub(start) > 365*24*time.Hour {
		return Range{}, ErrInvalidRange
	}
	duration := endExclusive.Sub(start)
	return Range{
		Key:             RangeCustom,
		CurrentStart:    start.UTC(),
		CurrentEnd:      endExclusive.UTC(),
		ComparisonStart: start.Add(-duration).UTC(),
		ComparisonEnd:   start.UTC(),
		Bucket:          "day",
	}, nil
}

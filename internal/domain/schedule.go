package domain

import "time"

type ScheduleType string

const (
	ScheduleTPlusN   ScheduleType = "T_PLUS_N"
	ScheduleWeekly   ScheduleType = "WEEKLY"
	ScheduleBiweekly ScheduleType = "BIWEEKLY"
)

type SettlementSchedule struct {
	ProcessorName               string
	ScheduleType                ScheduleType
	DaysAfterCapture            int
	SettlementDayOfWeek         *time.Weekday
	SettlementDaysOfMonth       []int
	CrossBorderDaysAfterCapture *int
}

func (s SettlementSchedule) ExpectedSettlementDate(capturedAt time.Time, isCrossBorder bool) time.Time {
	switch s.ScheduleType {
	case ScheduleTPlusN:
		days := s.DaysAfterCapture
		if isCrossBorder && s.CrossBorderDaysAfterCapture != nil {
			days = *s.CrossBorderDaysAfterCapture
		}
		return capturedAt.AddDate(0, 0, days)

	case ScheduleWeekly:
		if s.SettlementDayOfWeek == nil {
			return capturedAt
		}
		target := *s.SettlementDayOfWeek
		d := capturedAt.AddDate(0, 0, 1)
		for d.Weekday() != target {
			d = d.AddDate(0, 0, 1)
		}
		return d

	case ScheduleBiweekly:
		if len(s.SettlementDaysOfMonth) == 0 {
			return capturedAt
		}
		year, month, day := capturedAt.Date()
		loc := capturedAt.Location()
		for _, sd := range s.SettlementDaysOfMonth {
			if sd > day {
				return time.Date(year, month, sd, 0, 0, 0, 0, loc)
			}
		}
		nextMonth := capturedAt.AddDate(0, 1, 0)
		ny, nm, _ := nextMonth.Date()
		return time.Date(ny, nm, s.SettlementDaysOfMonth[0], 0, 0, 0, 0, loc)

	default:
		return capturedAt
	}
}

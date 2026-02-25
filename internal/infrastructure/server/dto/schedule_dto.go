package dto

import (
	"time"

	"github.com/andres-salazar/challenge-yuno/internal/domain"
)

type ScheduleRequest struct {
	ScheduleType                string `json:"schedule_type"`
	DaysAfterCapture            int    `json:"days_after_capture"`
	SettlementDayOfWeek         *int   `json:"settlement_day_of_week,omitempty"`
	SettlementDaysOfMonth       []int  `json:"settlement_days_of_month,omitempty"`
	CrossBorderDaysAfterCapture *int   `json:"cross_border_days_after_capture,omitempty"`
}

func (r ScheduleRequest) ToDomain(processorName string) domain.SettlementSchedule {
	s := domain.SettlementSchedule{
		ProcessorName:               processorName,
		ScheduleType:                domain.ScheduleType(r.ScheduleType),
		DaysAfterCapture:            r.DaysAfterCapture,
		SettlementDaysOfMonth:       r.SettlementDaysOfMonth,
		CrossBorderDaysAfterCapture: r.CrossBorderDaysAfterCapture,
	}
	if r.SettlementDayOfWeek != nil {
		dow := time.Weekday(*r.SettlementDayOfWeek)
		s.SettlementDayOfWeek = &dow
	}
	return s
}

type ScheduleResponse struct {
	ProcessorName               string `json:"processor_name"`
	ScheduleType                string `json:"schedule_type"`
	DaysAfterCapture            int    `json:"days_after_capture"`
	SettlementDayOfWeek         *int   `json:"settlement_day_of_week,omitempty"`
	SettlementDaysOfMonth       []int  `json:"settlement_days_of_month,omitempty"`
	CrossBorderDaysAfterCapture *int   `json:"cross_border_days_after_capture,omitempty"`
}

func FromSchedule(s domain.SettlementSchedule) ScheduleResponse {
	resp := ScheduleResponse{
		ProcessorName:               s.ProcessorName,
		ScheduleType:                string(s.ScheduleType),
		DaysAfterCapture:            s.DaysAfterCapture,
		SettlementDaysOfMonth:       s.SettlementDaysOfMonth,
		CrossBorderDaysAfterCapture: s.CrossBorderDaysAfterCapture,
	}
	if s.SettlementDayOfWeek != nil {
		dow := int(*s.SettlementDayOfWeek)
		resp.SettlementDayOfWeek = &dow
	}
	return resp
}

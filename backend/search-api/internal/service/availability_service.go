package service

import (
	"fmt"
	"os"
	"search-api/pkg/bookings"
	"strconv"
	"time"
)

type AvailabilityRequest struct {
	FromDate    string `json:"from_date"`
	ToDate      string `json:"to_date"`
	SlotMinutes int    `json:"slot_minutes"`
}

type AvailabilitySlot struct {
	Date  string `json:"date"`
	Start string `json:"start"`
	End   string `json:"end"`
}

type AvailabilityService struct {
	bookingsClient *bookings.Client
}

func NewAvailabilityService() *AvailabilityService {
	return &AvailabilityService{
		bookingsClient: bookings.NewClient(),
	}
}

func (s *AvailabilityService) GetAvailability(courtID string, req AvailabilityRequest) ([]AvailabilitySlot, error) {
	openHour := envInt("AVAILABILITY_OPEN_HOUR", 8)
	closeHour := envInt("AVAILABILITY_CLOSE_HOUR", 20)
	days := envInt("AVAILABILITY_DAYS", 7)
	slotMinutes := req.SlotMinutes
	if slotMinutes <= 0 {
		slotMinutes = envInt("AVAILABILITY_SLOT_MINUTES", 60)
	}

	from, to, err := parseDateRange(req.FromDate, req.ToDate, days)
	if err != nil {
		return nil, err
	}

	occupied, err := s.bookingsClient.GetOccupiedSlots(courtID)
	if err != nil {
		return nil, err
	}

	var slots []AvailabilitySlot
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		dateStr := d.Format("2006-01-02")
		for hour := openHour; hour < closeHour; hour++ {
			slotStart := time.Date(d.Year(), d.Month(), d.Day(), hour, 0, 0, 0, time.Local)
			slotEnd := slotStart.Add(time.Duration(slotMinutes) * time.Minute)
			if slotEnd.Hour() > closeHour || (slotEnd.Hour() == closeHour && slotEnd.Minute() > 0) {
				continue
			}
			if overlapsOccupied(slotStart, slotEnd, occupied) {
				continue
			}
			slots = append(slots, AvailabilitySlot{
				Date:  dateStr,
				Start: fmt.Sprintf("%02d:00", hour),
				End:   fmt.Sprintf("%02d:%02d", slotEnd.Hour(), slotEnd.Minute()),
			})
		}
	}
	return slots, nil
}

func overlapsOccupied(start, end time.Time, occupied []bookings.OccupiedSlot) bool {
	for _, o := range occupied {
		if start.Before(o.EndTime) && end.After(o.StartTime) {
			return true
		}
	}
	return false
}

func parseDateRange(fromStr, toStr string, defaultDays int) (time.Time, time.Time, error) {
	now := time.Now()
	from := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	to := from.AddDate(0, 0, defaultDays-1)

	if fromStr != "" {
		parsed, err := time.Parse("2006-01-02", fromStr)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("from_date inválido")
		}
		from = parsed
	}
	if toStr != "" {
		parsed, err := time.Parse("2006-01-02", toStr)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("to_date inválido")
		}
		to = parsed
	}
	if to.Before(from) {
		return time.Time{}, time.Time{}, fmt.Errorf("to_date debe ser posterior a from_date")
	}
	return from, to, nil
}

func envInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

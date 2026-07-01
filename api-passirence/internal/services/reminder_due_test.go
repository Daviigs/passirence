package services

import (
	"testing"
	"time"
)

func mustLoc(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func at(loc *time.Location, y int, m time.Month, d, hh, mm int) time.Time {
	return time.Date(y, m, d, hh, mm, 0, 0, loc)
}

func TestIsAppointmentDueForReminder_sixtyMinutesBefore(t *testing.T) {
	loc := mustLoc(t)
	startAt := at(loc, 2026, 7, 1, 10, 0)

	if isAppointmentDueForReminder(at(loc, 2026, 7, 1, 8, 59), startAt, 60) {
		t.Fatal("should not send before reminder window")
	}
	if !isAppointmentDueForReminder(at(loc, 2026, 7, 1, 9, 0), startAt, 60) {
		t.Fatal("should send at ideal reminder time")
	}
	if !isAppointmentDueForReminder(at(loc, 2026, 7, 1, 9, 4), startAt, 60) {
		t.Fatal("should send when scheduler runs late within appointment start")
	}
	if isAppointmentDueForReminder(at(loc, 2026, 7, 1, 10, 0), startAt, 60) {
		t.Fatal("should not send after appointment started")
	}
}

func TestIsAppointmentDueForReminder_zeroMinutes(t *testing.T) {
	loc := mustLoc(t)
	startAt := at(loc, 2026, 7, 1, 10, 0)

	if isAppointmentDueForReminder(at(loc, 2026, 7, 1, 9, 54), startAt, 0) {
		t.Fatal("should not send too early for zero-minute reminder")
	}
	if !isAppointmentDueForReminder(at(loc, 2026, 7, 1, 9, 55), startAt, 0) {
		t.Fatal("should send within scheduler window before start")
	}
	if !isAppointmentDueForReminder(at(loc, 2026, 7, 1, 9, 59), startAt, 0) {
		t.Fatal("should send just before start")
	}
}

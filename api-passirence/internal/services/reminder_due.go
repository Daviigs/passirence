package services

import (
	"api-passirence/internal/schedule"
	"time"
)

const reminderSchedulerInterval = 5 * time.Minute

// isAppointmentDueForReminder indica se o agendamento está na janela de envio do lembrete.
// Envia quando o horário ideal já passou (tolerância a atraso do scheduler) e o agendamento ainda não começou.
func isAppointmentDueForReminder(now, startAt time.Time, reminderMinutes int) bool {
	if !now.Before(startAt) {
		return false
	}

	if reminderMinutes <= 0 {
		// 0 min = lembrete no horário do agendamento; janela cobre um tick do scheduler.
		windowStart := startAt.Add(-reminderSchedulerInterval)
		return !now.Before(windowStart)
	}

	reminderAt := startAt.Add(-time.Duration(reminderMinutes) * time.Minute)
	return !now.Before(reminderAt)
}

func appointmentStartAt(date, startTime string, loc *time.Location) (time.Time, error) {
	parsedDate, err := schedule.ParseDate(date, loc)
	if err != nil {
		return time.Time{}, err
	}

	minutes, err := schedule.MinutesFromTime(startTime)
	if err != nil {
		return time.Time{}, err
	}

	return parsedDate.Add(time.Duration(minutes) * time.Minute), nil
}

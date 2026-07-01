package services

import (
	"context"
	"log"
	"time"

	"api-passirence/internal/config"
	integrationwhatsapp "api-passirence/internal/integrations/whatsapp"
	"api-passirence/internal/models"
	"api-passirence/internal/repositories"
	"api-passirence/internal/schedule"
)

// ReminderService processa lembretes automáticos de agendamentos.
type ReminderService struct {
	notifications *AppointmentNotificationService
	whatsapp      *integrationwhatsapp.Client
}

func NewReminderService() *ReminderService {
	whatsappCfg := config.LoadWhatsAppConfig()
	whatsappClient := integrationwhatsapp.NewClient(whatsappCfg)

	return &ReminderService{
		notifications: NewAppointmentNotificationService(whatsappClient),
		whatsapp:      whatsappClient,
	}
}

// ProcessDueReminders consulta agendamentos elegíveis e envia lembretes pendentes.
func (s *ReminderService) ProcessDueReminders(ctx context.Context) {
	if s.whatsapp == nil || !s.whatsapp.Enabled() {
		return
	}

	connected, err := s.whatsapp.IsConnected(ctx)
	if err != nil {
		log.Printf("lembrete: falha ao verificar conexão WhatsApp: %v", err)
		return
	}
	if !connected {
		log.Println("lembrete: WhatsApp desconectado, envio adiado")
		return
	}

	settings, err := repositories.GetSettings(ctx)
	if err != nil {
		log.Printf("lembrete: falha ao carregar configurações: %v", err)
		return
	}

	loc, err := time.LoadLocation(settings.Timezone)
	if err != nil {
		log.Printf("lembrete: timezone inválido (%s): %v", settings.Timezone, err)
		return
	}

	now := time.Now().In(loc)
	fromDate := now.Format(schedule.DateLayout)

	appointments, err := repositories.ListAppointmentsPendingReminder(ctx, fromDate)
	if err != nil {
		log.Printf("lembrete: falha ao listar agendamentos pendentes: %v", err)
		return
	}

	if len(appointments) == 0 {
		return
	}

	due := filterDueAppointments(appointments, now, loc, settings.ReminderMinutes)
	if len(due) == 0 {
		return
	}

	responses, err := (&AppointmentService{}).enrichAppointments(ctx, due)
	if err != nil {
		log.Printf("lembrete: falha ao enriquecer agendamentos: %v", err)
		return
	}

	responseByID := make(map[int]int, len(responses))
	for i, response := range responses {
		responseByID[response.ID] = i
	}

	for _, appointment := range due {
		idx, ok := responseByID[appointment.ID]
		if !ok {
			continue
		}

		response := responses[idx]
		serviceIDs := extractServiceIDs(appointment.Services)

		if err := s.notifications.SendAppointmentReminder(ctx, &response, serviceIDs); err != nil {
			log.Printf(
				"lembrete: falha ao enviar agendamento %d para %s: %v",
				appointment.ID,
				response.ClientName,
				err,
			)
			continue
		}

		marked, err := repositories.MarkAppointmentReminderSent(ctx, appointment.ID)
		if err != nil {
			log.Printf("lembrete: falha ao marcar agendamento %d como enviado: %v", appointment.ID, err)
			continue
		}
		if !marked {
			log.Printf("lembrete: agendamento %d já marcado por outra execução", appointment.ID)
			continue
		}

		log.Printf("lembrete: enviado para agendamento %d (cliente %s)", appointment.ID, response.ClientName)
	}
}

func filterDueAppointments(
	appointments []models.Appointment,
	now time.Time,
	loc *time.Location,
	reminderMinutes int,
) []models.Appointment {
	due := make([]models.Appointment, 0, len(appointments))

	for _, appointment := range appointments {
		if !models.IsActiveAppointmentStatus(appointment.Status) {
			continue
		}

		startAt, err := appointmentStartAt(appointment.Date, appointment.StartTime, loc)
		if err != nil {
			log.Printf(
				"lembrete: agendamento %d com data/horário inválidos (%s %s): %v",
				appointment.ID,
				appointment.Date,
				appointment.StartTime,
				err,
			)
			continue
		}

		if isAppointmentDueForReminder(now, startAt, reminderMinutes) {
			due = append(due, appointment)
		}
	}

	return due
}

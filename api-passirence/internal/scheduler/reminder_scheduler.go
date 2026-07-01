package scheduler

import (
	"context"
	"log"
	"sync"
	"time"

	"api-passirence/internal/services"
)

const reminderTickInterval = 5 * time.Minute

// ReminderProcessor executa uma rodada de lembretes.
type ReminderProcessor interface {
	ProcessDueReminders(ctx context.Context)
}

// ReminderScheduler executa lembretes automaticamente em intervalo fixo.
type ReminderScheduler struct {
	processor ReminderProcessor
	interval  time.Duration
	mu        sync.Mutex
}

func NewReminderScheduler(processor ReminderProcessor) *ReminderScheduler {
	return &ReminderScheduler{
		processor: processor,
		interval:  reminderTickInterval,
	}
}

// Run inicia o loop do scheduler. Bloqueia até o contexto ser cancelado.
func (s *ReminderScheduler) Run(ctx context.Context) {
	log.Printf("lembrete: scheduler iniciado (intervalo %s)", s.interval)

	s.runOnce(ctx)

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("lembrete: scheduler encerrado")
			return
		case <-ticker.C:
			s.runOnce(ctx)
		}
	}
}

func (s *ReminderScheduler) runOnce(ctx context.Context) {
	if !s.mu.TryLock() {
		log.Println("lembrete: execução anterior em andamento, pulando tick")
		return
	}
	defer s.mu.Unlock()

	s.processor.ProcessDueReminders(ctx)
}

// StartReminderScheduler inicia o scheduler em goroutine dedicada.
func StartReminderScheduler(ctx context.Context) {
	processor := services.NewReminderService()
	scheduler := NewReminderScheduler(processor)
	go scheduler.Run(ctx)
}

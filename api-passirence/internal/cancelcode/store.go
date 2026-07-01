package cancelcode

import (
	"sync"
	"time"
)

const TTL = 5 * time.Minute

// ValidateResult indica o resultado da validação de um código.
type ValidateResult int

const (
	Valid ValidateResult = iota
	NotFound
	Expired
	Mismatch
)

type entry struct {
	code      string
	expiresAt time.Time
}

// Store mantém códigos de cancelamento em memória, vinculados ao agendamento.
type Store struct {
	mu      sync.Mutex
	entries map[int]entry
}

func NewStore() *Store {
	return &Store{
		entries: make(map[int]entry),
	}
}

// Set gera/substitui o código de um agendamento.
func (s *Store) Set(appointmentID int, code string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.purgeExpiredLocked()
	s.entries[appointmentID] = entry{
		code:      code,
		expiresAt: time.Now().Add(TTL),
	}
}

// Validate verifica o código sem removê-lo (remoção fica a cargo do caller após sucesso).
func (s *Store) Validate(appointmentID int, code string) ValidateResult {
	s.mu.Lock()
	defer s.mu.Unlock()

	e, ok := s.entries[appointmentID]
	if !ok {
		return NotFound
	}

	if time.Now().After(e.expiresAt) {
		delete(s.entries, appointmentID)
		return Expired
	}

	if e.code != code {
		return Mismatch
	}

	return Valid
}

// Remove exclui o código de um agendamento.
func (s *Store) Remove(appointmentID int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.entries, appointmentID)
}

func (s *Store) purgeExpiredLocked() {
	now := time.Now()
	for id, e := range s.entries {
		if now.After(e.expiresAt) {
			delete(s.entries, id)
		}
	}
}

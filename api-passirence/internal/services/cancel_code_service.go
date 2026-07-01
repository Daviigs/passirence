package services

import (
	"crypto/rand"
	"fmt"
	"math/big"

	"api-passirence/internal/cancelcode"
)

// CancelCodeService gerencia códigos de confirmação de cancelamento em memória.
type CancelCodeService struct {
	store *cancelcode.Store
}

func NewCancelCodeService() *CancelCodeService {
	return &CancelCodeService{
		store: cancelcode.NewStore(),
	}
}

// Generate cria um código de 4 dígitos e o associa ao agendamento, substituindo qualquer anterior.
func (s *CancelCodeService) Generate(appointmentID int) (string, error) {
	code, err := randomNumericCode(4)
	if err != nil {
		return "", err
	}
	s.store.Set(appointmentID, code)
	return code, nil
}

// Validate verifica o código sem consumi-lo.
func (s *CancelCodeService) Validate(appointmentID int, code string) cancelcode.ValidateResult {
	return s.store.Validate(appointmentID, code)
}

// Remove exclui o código do agendamento.
func (s *CancelCodeService) Remove(appointmentID int) {
	s.store.Remove(appointmentID)
}

func randomNumericCode(length int) (string, error) {
	max := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(length)), nil)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", fmt.Errorf("gerar código: %w", err)
	}
	format := fmt.Sprintf("%%0%dd", length)
	return fmt.Sprintf(format, n.Int64()), nil
}

package dtos

// ConfirmCancelAppointmentRequest body de POST /appointments/:id/cancel/confirm.
type ConfirmCancelAppointmentRequest struct {
	Code string `json:"code"`
}

// CancelRequestResponse resposta de POST /appointments/:id/cancel/request.
type CancelRequestResponse struct {
	Message string `json:"message"`
}

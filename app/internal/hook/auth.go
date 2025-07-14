package hook

import "github.com/pocketbase/pocketbase/core"

func (h *Hook) otpRequest(e *core.RecordCreateOTPRequestEvent) error {
	return h.service.Authorization().OtpRequest(e)
}


package hook

import (
	"github.com/pocketbase/pocketbase/core"
	"gitlab.yurtal.tech/company/hisobai/pkg/utils"
	"strings"
)

func recordRequestOTPRequestEventWrapper(fn func(e *core.RecordCreateOTPRequestEvent) error) func(e *core.RecordCreateOTPRequestEvent) error {
	return func(e *core.RecordCreateOTPRequestEvent) error {
		err := fn(e)
		if err != nil {
			return err
		}
		return e.Next()
	}
}



func mailerRecordOTPSendEventWrapper(e *core.MailerRecordEvent) error {
	email := e.Record.GetString("email")
	splitEmail := strings.Split(email, "@")
	phone := splitEmail[0]
	if utils.IsValidUzbPhoneNumber(phone) {
		return nil
	}
	return e.Next()
}



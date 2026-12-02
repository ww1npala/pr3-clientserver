package email

import (
	"fmt"
	"net/smtp"
)

func SendAlert(to, subject, body string) error {
	from := "secure-alert-gateway@internal.net"
	addr := "127.0.0.1:1025"

	msg := []byte(fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s\r\n",
		from, to, subject, body,
	))

	return smtp.SendMail(addr, nil, from, []string{to}, msg)
}

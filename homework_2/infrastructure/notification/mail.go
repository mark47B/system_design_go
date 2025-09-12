package notification

import (
	"bis_system_architecture/ddd/store/app"
	"fmt"
)

type EmailNotifier struct {
	smtpAddr string
}

func NewEmailNotifier(addr string) app.Notifier {
	return &EmailNotifier{smtpAddr: addr}
}

func (e *EmailNotifier) Send(to, subject, body string) error {
	fmt.Printf("Sending email to %s: %s\n%s\n", to, subject, body)
	return nil
}

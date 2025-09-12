package notification_test

import (
	"testing"

	"bis_system_architecture/ddd/store/app"
	infr "bis_system_architecture/ddd/store/infrastructure/notification"

	"github.com/stretchr/testify/require"
)

func TestNewEmailNotifier(t *testing.T) {
	addr := "smtp://localhost:25"
	notifier := infr.NewEmailNotifier(addr)

	// Проверяем, что объект реализует интерфейс app.Notifier
	var _ app.Notifier = notifier
}

func TestEmailNotifier_Send(t *testing.T) {
	notifier := infr.NewEmailNotifier("smtp://localhost:25")
	err := notifier.Send("user@example.com", "subject", "body")
	require.NoError(t, err)
}

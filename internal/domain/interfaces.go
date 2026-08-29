package domain

import (
	"context"

	"github.com/nuttech/bell/v2"
	"github.com/winterkl/shift-compliance-engine/pkg/email"
)

//go:generate mockgen -source=interfaces.go -destination=interfaces_mock.go -package=domain

type TransactionManager interface {
	Do(ctx context.Context, fn func(context.Context) error) error
}

type Dispatcher interface {
	Ring(event string, message bell.Message) error
}

type Notifier interface {
	SendMessageJSON(clientID interface{}, message string) error
}

type Logger interface {
	Warning(message string, args ...any)
	Info(message string, args ...any)
	Debug(message string, args ...any)
	Error(message string, args ...any)
	Log(ctx context.Context, level int, message string, args ...any)
}

type MailSender interface {
	SendMail(message, subject string, emails ...string) error
	SendMailV2(iData email.IMailData) error
}

type Audit interface {
	Create(ctx context.Context, logEvent *LogEvent) error
}

type OAuth interface {
	ValidateUserToken(ctx context.Context, token string) (bool, error)
	GetUserTokenData(ctx context.Context, token string) (map[string]interface{}, error)
	GetUserIdentity(ctx context.Context, login string) (UserIdentity, error)
}

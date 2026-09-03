package di

import (
	"log"

	"github.com/avito-tech/go-transaction-manager/trm/manager"
	"github.com/gin-gonic/gin"
	"github.com/nuttech/bell/v2"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	"github.com/winterkl/shift-compliance-engine/pkg/email"
	"github.com/winterkl/shift-compliance-engine/pkg/httpserver"
	"github.com/winterkl/shift-compliance-engine/pkg/logger"
	"github.com/winterkl/shift-compliance-engine/pkg/postgres"
	"github.com/winterkl/shift-compliance-engine/pkg/tracer"
	"github.com/winterkl/shift-compliance-engine/pkg/transliterator"
	"github.com/winterkl/shift-compliance-engine/pkg/trmbun"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

type noOpNotifier struct{}

func (n *noOpNotifier) SendMessageJSON(_ interface{}, _ string) error {
	return nil
}

func (c *Container) Logger() domain.Logger {
	if c.logger == nil {
		c.logger = logger.New(logger.Env(c.cfg.App.Env), logger.WithService(c.cfg.App.Service))
	}

	return c.logger
}

func (c *Container) DB() *postgres.Postgres {
	if c.db == nil {
		db, err := postgres.New(
			c.cfg.Pg.User,
			c.cfg.Pg.Password,
			c.cfg.Pg.Host,
			c.cfg.Pg.Port,
			c.cfg.Pg.DbName,
			c.cfg.Pg.SslMode,
		)
		if err != nil {
			log.Fatal(err)
		}

		c.db = db
	}

	return c.db
}

func (c *Container) Gin() *gin.Engine {
	if c.handler == nil {
		handler := gin.New()

		if c.cfg.Tracer.IsEnabled {
			traceProvider, err := tracer.NewTraceProvider(c.cfg.Tracer.Host, c.cfg.Tracer.Service, c.cfg.Tracer.DeploymentKey)
			if err != nil {
				log.Fatal(err)
			}

			otel.SetTracerProvider(traceProvider)
			otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))
			handler.Use(otelgin.Middleware(c.cfg.Tracer.Service))
		}

		c.handler = handler
	}

	return c.handler
}

func (c *Container) HTTPServer() *httpserver.Server {
	if c.httpserver == nil {
		c.httpserver = httpserver.NewHttpServer(c.cfg.Http.Host, c.cfg.Http.Port, c.Gin())
	}

	return c.httpserver
}

func (c *Container) Notifier() domain.Notifier {
	if c.notifier == nil {
		c.notifier = &noOpNotifier{}
	}

	return c.notifier
}

func (c *Container) SMTPClient() *email.SmtpClient {
	if c.smtpClient == nil {
		c.smtpClient = email.NewSmtpClient(c.cfg.Smtp.Host, c.cfg.Smtp.User, c.cfg.Smtp.Password, c.cfg.Smtp.Port)
	}

	return c.smtpClient
}

func (c *Container) Dispatcher() *bell.Events {
	if c.dispatcher == nil {
		c.dispatcher = bell.New()
	}

	return c.dispatcher
}

func (c *Container) TransactionManager() domain.TransactionManager {
	if c.trManager == nil {
		c.trManager = manager.Must(trmbun.NewDefaultFactory(c.DB()))
	}

	return c.trManager
}

func (c *Container) Transliterator() *transliterator.Transliterator {
	if c.trans == nil {
		c.trans = transliterator.New()
	}

	return c.trans
}

package trmbun

import (
	"database/sql"

	"github.com/avito-tech/go-transaction-manager/trm"
)

type Opt func(*Settings) error

func WithTxOptions(opts *sql.TxOptions) Opt {
	return func(s *Settings) error {
		*s = s.setTrOpts(opts)

		return nil
	}
}

type Settings struct {
	trm.Settings
	txOpts *sql.TxOptions
}

func NewSettings(trms trm.Settings, oo ...Opt) (Settings, error) {
	s := &Settings{Settings: trms, txOpts: nil}

	for _, o := range oo {
		if err := o(s); err != nil {
			return Settings{}, err
		}
	}

	return *s, nil
}

func MustSettings(trms trm.Settings, oo ...Opt) Settings {
	s, err := NewSettings(trms, oo...)
	if err != nil {
		panic(err)
	}

	return s
}

func (s Settings) EnrichBy(in trm.Settings) (res trm.Settings) {
	external, ok := in.(Settings)
	if ok {
		if s.TxOpts() == nil {
			s = s.setTrOpts(external.TxOpts())
		}
	}

	s.Settings = s.Settings.EnrichBy(in)

	return s
}

// TxOpts returns trm.CtxKey for the trm.Transaction.
func (s Settings) TxOpts() *sql.TxOptions {
	return s.txOpts
}

func (s Settings) setTrOpts(opts *sql.TxOptions) Settings {
	s.txOpts = opts

	return s
}

package trmbun

import (
	"context"

	"github.com/uptrace/bun"

	"github.com/avito-tech/go-transaction-manager/trm"
)

func NewDefaultFactory(db bun.IDB) trm.TrFactory {
	return func(ctx context.Context, trms trm.Settings) (context.Context, trm.Transaction, error) {
		s, _ := trms.(Settings)

		return NewTransaction(ctx, s.TxOpts(), db)
	}
}

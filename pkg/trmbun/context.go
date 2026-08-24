package trmbun

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand"

	"github.com/avito-tech/go-transaction-manager/trm"
	trmcontext "github.com/avito-tech/go-transaction-manager/trm/context"
	"github.com/uptrace/bun"
)

var DefaultCtxGetter = NewCtxGetter(trmcontext.DefaultManager)

type CtxGetter struct {
	ctxManager trm.СtxManager
}

func NewCtxGetter(c trm.СtxManager) *CtxGetter {
	return &CtxGetter{ctxManager: c}
}

func (c *CtxGetter) DefaultTrOrDB(ctx context.Context, db bun.IDB) bun.IDB {
	if tr := c.ctxManager.Default(ctx); tr != nil {
		return c.convert(tr)
	}

	return db
}

func (c *CtxGetter) TrOrDB(ctx context.Context, key trm.CtxKey, db bun.IDB) bun.IDB {
	if tr := c.ctxManager.ByKey(ctx, key); tr != nil {
		return c.convert(tr)
	}

	return db
}

func (c *CtxGetter) convert(tr trm.Transaction) bun.IDB {
	if tx, ok := tr.Transaction().(bun.IDB); ok {
		return tx
	}

	return nil
}

func (c *CtxGetter) InTx(ctx context.Context, opts *sql.TxOptions, db bun.IDB, fn func(ctx context.Context, tx bun.Tx) error) error {

	// Если в контексте уже есть транзакция — используем её
	if tr := c.ctxManager.Default(ctx); tr != nil {
		if tx, ok := tr.Transaction().(bun.Tx); ok {
			return fn(ctx, tx)
		}
		return fmt.Errorf("CtxGetter.InTx: unexpected transaction type %T", tr.Transaction())
	}

	// Иначе открываем новую транзакцию
	return db.RunInTx(ctx, opts, func(ctx context.Context, tx bun.Tx) error {

		trmTx := &Transaction{
			tx: tx,
		}

		ctx = c.ctxManager.SetDefault(ctx, trmTx)

		return fn(ctx, tx)
	})
}

func (c *CtxGetter) InNestedTx(ctx context.Context, opts *sql.TxOptions, db bun.IDB, fn func(ctx context.Context, tx bun.Tx) error) error {
	// 1. Проверяем наличие существующей транзакции в контексте
	tr := c.ctxManager.Default(ctx)

	// Если транзакции в контексте нет — открываем новую
	if tr == nil {
		return db.RunInTx(ctx, opts, fn)
	}

	tx, ok := tr.Transaction().(bun.Tx)
	if !ok {
		return fmt.Errorf("CtxGetter.InNestedTx: unexpected transaction type %T", tr.Transaction())
	}

	// 2. Если транзакция уже есть, мы используем SAVEPOINT.
	// Важно: sql.TxOptions (например, Isolation Level) нельзя применить к SAVEPOINT,
	// так как они задаются только при старте транзакции. Опции будут проигнорированы.

	spName := fmt.Sprintf("sp_%x", rand.Uint64())

	// 3. Устанавливаем точку сохранения
	if _, err := tx.ExecContext(ctx, "SAVEPOINT "+spName); err != nil {
		return fmt.Errorf("create savepoint: %w", err)
	}

	// 4. Выполняем функцию
	err := fn(ctx, tx)
	if err != nil {
		// В случае ошибки откатываемся к точке сохранения
		if _, rbErr := tx.ExecContext(ctx, "ROLLBACK TO SAVEPOINT "+spName); rbErr != nil {
			return fmt.Errorf("rollback to savepoint failed: %w (original error: %w)", rbErr, err)
		}
		return err
	}

	// 5. Если всё успешно, освобождаем ресурсы точки сохранения
	if _, err = tx.ExecContext(ctx, "RELEASE SAVEPOINT "+spName); err != nil {
		return fmt.Errorf("release savepoint: %w", err)
	}

	return nil
}

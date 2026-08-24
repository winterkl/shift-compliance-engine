package postgres

import (
	"context"
	"fmt"
	"math"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	paginate_v2 "github.com/winterkl/shift-compliance-engine/pkg/paginate"

	"log"
)

const (
	_errorCodeConstraint       = "23503"
	_errorCodeUniqueConstraint = "23505"
)

type ErrorsCode struct {
	CodeConstraint       string
	CodeUniqueConstraint string
}

type Postgres struct {
	*bun.DB
	Errors ErrorsCode
}

func New(user, password, host, port, dbName, sslMode string) (*Postgres, error) {

	pg := &Postgres{
		Errors: ErrorsCode{
			CodeConstraint:       _errorCodeConstraint,
			CodeUniqueConstraint: _errorCodeUniqueConstraint,
		},
	}

	url := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", user, password, host, port, dbName, sslMode)
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("pgxpool.ParseConfig: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, fmt.Errorf("pgxpool.NewWithConfig: %w", err)
	}

	sqlDB := stdlib.OpenDBFromPool(pool)
	if err = sqlDB.Ping(); err != nil {
		log.Fatal(err)
	}

	pg.DB = bun.NewDB(sqlDB, pgdialect.New())

	return pg, nil
}

func (p *Postgres) BuildRelations(sQuery *bun.SelectQuery, relations ...domain.DBRelation) {
	for ix := range relations {
		sQuery.Relation(relations[ix].Title, func(query *bun.SelectQuery) *bun.SelectQuery {
			if len(relations[ix].Columns) == 0 {
				return query.ExcludeColumn("*")
			}
			return query.Column(relations[ix].Columns...)
		})
	}
}

func (p *Postgres) WithPagination(ctx context.Context, query *bun.SelectQuery, pagination *paginate_v2.Pagination) error {

	if pagination != nil {
		// Пагинация - bun_paginate
		paginator := newPaginator(ctx, query, pagination.Page, pagination.Limit)
		// Общее количество страниц
		totalPages, err := paginator.calcTotalPages()
		if err != nil {
			return err
		}
		pagination.Total = totalPages

		// Если количество страниц < номера запрашиваемой страницы
		if totalPages < pagination.Page {
			return nil
		}
		// Выполняем пагинацию
		paginator.addPagination()
	}
	return nil
}

type Paginator struct {
	ctx       context.Context
	baseQuery *bun.SelectQuery
	page      int
	limit     int
}

func newPaginator(ctx context.Context, baseQuery *bun.SelectQuery, page, limit int) *Paginator {
	return &Paginator{
		ctx:       ctx,
		baseQuery: baseQuery,
		page:      page,
		limit:     limit,
	}
}

func (p *Paginator) addPagination() {
	offset := (p.page - 1) * p.limit
	p.baseQuery.Offset(offset).Limit(p.limit)
}

func (p *Paginator) calcTotalPages() (int, error) {
	recordCount, err := p.baseQuery.Count(p.ctx)
	if err != nil {
		return 0, fmt.Errorf("bun_paginate - CalcTotalPages - baseQuery.Count: %w", err)
	}
	return int(math.Ceil(float64(recordCount) / float64(p.limit))), nil
}

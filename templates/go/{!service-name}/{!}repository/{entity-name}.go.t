package repository

import (
	"context"
	"▶Service➡Module≔◀/entity"

	"github.com/uptrace/bun"
)

type ▶EntityName◀ struct {
	db *bun.DB
}

func (r *▶EntityName◀) Create(ctx context.Context, e *entity.▶EntityName◀) error {
	_, err := r.db.NewInsert().Model(e).Returning("*").Exec(ctx)
	return err
}

package repository

import (
	"database/sql"
	"time"
	"▶Service➡Module≔◀/entity"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

type Config struct {
	Host     string
	Port     string
	Database string
	User     string
	Password string
}

type Repositories struct {
⏩	▶EntityName◀ *▶EntityName◀⏪
}

func New(c Config) (*Repositories, *bun.DB) {
	db := bun.NewDB(
		sql.OpenDB(
			pgdriver.NewConnector(
				pgdriver.WithAddr(c.Host+":"+c.Port),
				pgdriver.WithDatabase(c.Database),
				pgdriver.WithUser(c.User),
				pgdriver.WithPassword(c.Password),
				pgdriver.WithDialTimeout(time.Second*10),
				pgdriver.WithTLSConfig(nil),
			),
		),
		pgdialect.New(),
	)

⏩↵▶⬇Entity➡M2m↔	db.RegisterModel((*entity.▶EntityName◀)(nil))◀⏪

	return &Repositories{
		// maker:keep-di-repositories
⏩		▶EntityName◀: &▶EntityName◀{db},⏪
	}, db
}

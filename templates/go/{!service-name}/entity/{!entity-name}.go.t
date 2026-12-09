package entity

import "github.com/uptrace/bun"

type ▶EntityName◀ struct {
	bun.BaseModel `bun:"table:▶⬇Entity➡NameDb◀"`

⏩	▶⬇AttributeName◀ ▶⬇Attribute➡Nullable↔*◀▶⬇Attribute➡TypeGo◀ `bun:"▶⬇Attribute➡NameDb◀▶⬇Attribute➡PrimaryKey↔,pk◀▶⬇Attribute➡NullZero↔,nullzero◀"` // maker:type_db=▶⬇Attribute➡TypeDb◀▶,default=▶⬇Attribute➡Default◀◀▶,fk=▶⬇Attribute➡FkTable◀|▶⬇Attribute➡FkType◀◀⏪
}

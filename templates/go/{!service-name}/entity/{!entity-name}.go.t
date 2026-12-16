package entity

import "github.com/uptrace/bun"

type ▶EntityName◀ struct {
	bun.BaseModel `bun:"table:▶⬇Entity➡NameDb◀"`

⏩	▶⬇AttributeName◀ ▶⬇Attribute➡Nullable↔*◀▶⬇Attribute➡TypeGo◀ `bun:"▶⬇Attribute➡NameDb◀▶⬇Attribute➡PrimaryKey↔,pk◀"` // maker:type_db=▶⬇Attribute➡TypeDb◀▶,default=▶⬇Attribute➡Default◀◀▶⬇Attribute➡Unique↔,unique◀▶,fk=▶⬇Attribute➡FkTable◀|▶⬇Attribute➡FkColumn◀◀▶,ek=▶⬇Attribute➡EkService◀|▶⬇Attribute➡EkTable◀|▶⬇Attribute➡EkColumn◀◀⏪

⏩↵	▶⬇Relation➡Name◀ ▶⬇Relation➡GoType◀ `bun:"▶⬇Relation➡Tag◀,join:▶⬇Relation➡JoinFrom◀=▶⬇Relation➡JoinTo◀"`⏪
}

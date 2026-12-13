package models

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// Круг object разрешён, если хоть одно поле в нём array или optional (№31).
func TestRecursiveFields(t *testing.T) {
	ref := func(field, from, to string) DtoRef { return DtoRef{Field: gid(field), From: gid(from), To: gid(to)} }
	soft := func(field, from, to string) DtoRef {
		r := ref(field, from, to)
		r.Indirect = true
		return r
	}
	tests := []struct {
		name string
		refs []DtoRef
		want []string
	}{
		{"ссылок нет", nil, nil},
		{"цепочка", []DtoRef{ref("a.b", "a", "b"), ref("b.c", "b", "c")}, nil},
		{"сам на себя", []DtoRef{ref("a.a", "a", "a")}, []string{"a.a"}},
		{"сам на себя через array", []DtoRef{soft("a.a", "a", "a")}, nil},
		{"через два Dto", []DtoRef{ref("a.b", "a", "b"), ref("b.c", "b", "c"), ref("c.a", "c", "a")}, []string{"a.b", "b.c", "c.a"}},
		{"через два Dto, одно поле optional", []DtoRef{ref("a.b", "a", "b"), soft("b.c", "b", "c"), ref("c.a", "c", "a")}, nil},
		{"второе поле замыкает круг", []DtoRef{soft("a.b", "a", "b"), ref("a.b2", "a", "b"), ref("b.a", "b", "a")}, []string{"a.b2", "b.a"}},
		{"поле ведёт в чужой круг", []DtoRef{ref("a.b", "a", "b"), ref("b.b", "b", "b")}, []string{"b.b"}},
		{"ромб", []DtoRef{ref("a.b", "a", "b"), ref("a.c", "a", "c"), ref("b.d", "b", "d"), ref("c.d", "c", "d")}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := map[uuid.UUID]bool{}
			for _, f := range tt.want {
				want[gid(f)] = true
			}
			assert.Equal(t, want, RecursiveFields(tt.refs))
		})
	}
}

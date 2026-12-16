package models_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/util/typeconv"
)

func clientState(t *testing.T, c *models.Client) models.ClientState {
	t.Helper()
	st, err := c.State()
	require.NoError(t, err)
	return st
}

// writeState пишет состояние, проверяет, что в коде записано именно оно, и что повтор ничего не меняет.
func writeState(t *testing.T, dir string, c *models.Client, st models.ClientState) *models.Client {
	t.Helper()
	require.NoError(t, c.CheckState(st))
	require.NoError(t, c.SetState(st))
	assert.Equal(t, st, clientState(t, c))
	require.NoError(t, c.Service().Flush())
	buildService(t, dir)

	return clientNamed(t, readShop(t, "go", dir), c.Name())
}

// Состояние клиента записывается целиком: имена меняются местами, новые узлы встают на свои места, круг
// ссылок, которого нет в итоге, записи не мешает, настройки методов остаются.
func TestClientSetState(t *testing.T) {
	dir, svc := newService(t, "go")
	c := userClient(t, svc)
	require.NoError(t, svc.Flush())
	st := clientState(t, c)
	profile, user := &st.Dtos[1], &st.Dtos[2]
	require.Equal(t, []string{"profile", "user"}, []string{profile.Name, user.Name})

	// user.profile — Dto, который теперь сам содержит user
	profile.Name, user.Name = user.Name, profile.Name
	user.Fields[0].Name, user.Fields[1].Name = user.Fields[1].Name, user.Fields[0].Name
	user.Fields[1].Type.Optional = true
	owner := models.ClientField{Id: uuid.New(), Ref: "ownerName", Name: "owner", Type: typeconv.FieldType{Name: typeconv.Object, Dto: user.Id}}
	profile.Fields = append([]models.ClientField{owner}, profile.Fields...)
	first := models.ClientDto{Id: uuid.New(), Ref: "created", Section: models.SectionResponse, Name: "created", Fields: []models.ClientField{
		{Id: uuid.New(), Ref: "id", Name: "id", Type: scalar("int")},
	}}
	st.Dtos = append([]models.ClientDto{st.Dtos[0], first}, st.Dtos[1:]...)
	st.Methods[1].Name, st.Methods[1].Response, st.Methods[1].Ref = "user_add", first.Id, "user/add"
	create := models.ClientMethod{Id: uuid.New(), Ref: "user/create", Name: "user_create", Method: "POST", Path: "/user", Response: first.Id}
	st.Methods = append([]models.ClientMethod{create}, st.Methods...)

	c = writeState(t, dir, c, st)
	code := read(t, dir+"/shop/client/user-service/response.go")
	assert.Regexp(t, `(?s)type CreatedResponse .*type UserResponse struct \{\n\tOwner +ProfileResponse +.json:"ownerName". // maker:field=ownerName\n\tBornAt .*type ProfileResponse`, code)
	methods := read(t, dir+"/shop/client/user-service/client.go")
	assert.Regexp(t, `(?s)UserCreate\(.*UserGet\(.*// maker:endpoint=user/add\nfunc \(c \*Client\) UserAdd\(.*CreatedResponse.*30000`, methods)

	// пусто — от клиента остаётся подключение
	c = writeState(t, dir, c, models.ClientState{})
	assert.Empty(t, clientState(t, c).Methods)
}

// Недопустимое в новом и изменённом — ошибка до записи; прежний код не проверяется.
func TestClientCheckState(t *testing.T) {
	_, svc := newService(t, "go")
	c := userClient(t, svc)
	st := clientState(t, c)
	require.NoError(t, c.CheckState(st))

	for text, edit := range map[string]func(st *models.ClientState){
		"endpoint 'user / get': unknown type of request or response":   func(st *models.ClientState) { st.Methods[0].Request = models.UnknownDto },
		"endpoint 'user / touch': unknown type of request or response": func(st *models.ClientState) { st.Methods[1].Response = models.UnknownDto },
		"endpoint 'user / get': 'HEAD' must be one of":                 func(st *models.ClientState) { st.Methods[0].Method = "HEAD" },
		"field 'response / user / full_name': unknown type": func(st *models.ClientState) {
			st.Dtos[2].Fields[0].Type = typeconv.FieldType{}
		},
		"field 'response / user / full_name': '1st' must be snake_case": func(st *models.ClientState) { st.Dtos[2].Fields[0].Name = "1st" },
	} {
		st := clientState(t, c)
		edit(&st)
		var errs models.FieldErrors
		require.ErrorAs(t, c.CheckState(st), &errs, text)
		assert.Equal(t, "items", errs[0].Name)
		assert.Contains(t, errs[0].Message, text)
	}
}

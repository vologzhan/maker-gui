package repository

import (
	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/models"
)

// Запись нескольких сервисов («Устройство» п. 4): правка источника в памяти, за ней — клиентов других
// сервисов, затем проверка файлов всех затронутых и запись, источник первым (при переименовании и удалении
// сервиса — последним, service_links.go).

// flushServices записывает сервисы services по порядку. Изменён на диске хоть один их файл — не записано
// ничего (№36).
func flushServices(services ...*models.Service) error {
	if len(services) > 1 { // файлы единственного проверит сам Flush
		for _, s := range services {
			if err := s.CheckUnchanged(); err != nil {
				return err
			}
		}
	}
	for _, s := range services {
		if err := s.Flush(); err != nil {
			return err
		}
	}

	return nil
}

// changeApi — запись раздела API сервиса s: change правит его в памяти, клиенты к нему следуют за правкой;
// имена узлов, которые ops оставляет прежними, не меняются. Вызывать из writeDraft.
func (r *Repositories) changeApi(s *models.Service, ops []models.LinkOp, change func() error) error {
	before, clients, err := followers(s)
	if err != nil {
		return err
	}
	if err := change(); err != nil {
		return err
	}
	changed, err := followChange(s, before, clients, models.KeptNames(ops))
	if err != nil {
		return midWrite(err)
	}

	services := []*models.Service{s}
	for _, c := range changed {
		services = append(services, c.Service())
	}
	if err := flushServices(services...); err != nil {
		return err
	}
	for _, c := range changed {
		if err := r.renewClient(c); err != nil {
			return err
		}
	}

	return nil
}

// followers — снимок API сервиса s и клиенты к нему из других сервисов; клиентов нет — снимок пуст.
func followers(s *models.Service) (models.SourceApi, []models.Follower, error) {
	var src models.SourceApi
	clients, err := clientsOf(s)
	if err != nil || len(clients) == 0 {
		return src, nil, err
	}
	if src, err = sourceApi(s); err != nil {
		return src, nil, err
	}
	out := make([]models.Follower, 0, len(clients))
	for _, c := range clients {
		st, err := c.State()
		if err != nil {
			return src, nil, err
		}
		out = append(out, models.Follower{Client: c, State: models.LinkClient(src, st)})
	}

	return src, out, nil
}

// clientsOf — клиенты к сервису s в сервисах его набора.
func clientsOf(s *models.Service) ([]*models.Client, error) {
	services, err := s.Root().Services()
	if err != nil {
		return nil, err
	}
	var out []*models.Client
	for _, other := range services {
		clients, err := other.Clients()
		if err != nil {
			return nil, err
		}
		for _, c := range clients {
			if c.Source() == s.Name() {
				out = append(out, c)
			}
		}
	}

	return out, nil
}

// followChange приводит clients к API сервиса s после правки; ответ — клиенты, чей код изменился.
func followChange(s *models.Service, before models.SourceApi, clients []models.Follower, keep []uuid.UUID) ([]*models.Client, error) {
	if len(clients) == 0 {
		return nil, nil
	}
	after, err := sourceApi(s)
	if err != nil {
		return nil, err
	}
	var changed []*models.Client
	for _, c := range clients {
		st := models.FollowSource(before, after, c.State, keep)
		if st.SameCode(c.State) {
			continue
		}
		if err := c.Client.SetState(st); err != nil {
			return nil, err
		}
		changed = append(changed, c.Client)
	}

	return changed, nil
}

// withClients дополняет список правки области areaId клиентами других сервисов; root — правка самого узла
// в источнике. Ручной клиент и незаписанный сервис источником не бывают.
func (r *Repositories) withClients(areaId uuid.UUID, g models.ApiGraph, list models.LinkList, root models.SourceEdit) (models.LinkList, error) {
	s, ok := r.services[areaId]
	if !ok {
		return list, nil
	}
	src, clients, err := followers(s)
	if err != nil || len(clients) == 0 {
		return list, err
	}

	return models.FollowLinks(g, list, src, root, clients)
}

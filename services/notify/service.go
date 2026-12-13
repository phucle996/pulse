package main

type NotifyService struct {
	repo *NotifyRepo
}

func (s *NotifyService) ListInbox(user string, limit int) (int, string) {
	payload, ok := s.repo.ListInbox(user, limit)
	if !ok || payload == "" {
		return 500, `{"error":"failed to list notifications"}`
	}
	return 200, payload
}

func (s *NotifyService) MarkAllRead(user string) (int, string) {
	payload, ok := s.repo.MarkAllRead(user)
	if !ok || payload == "" {
		return 500, `{"error":"failed to mark notifications read"}`
	}
	return 200, payload
}

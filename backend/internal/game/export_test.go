package game

func (s *Service) Join(code string, m Member, c Client) (*Room, error) {
	return s.join(code, m, c)
}

func (s *Service) OpenSockets() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.sockets)
}

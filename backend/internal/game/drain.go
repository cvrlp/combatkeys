package game

import (
	"context"
	"errors"
)

var ErrDraining = errors.New("game: the server is shutting down")

func (s *Service) Drain(ctx context.Context) error {
	rooms := s.openRooms()
	s.log.Info("draining", "rooms", len(rooms))
	for _, room := range rooms {
		room.Drain()
	}
	for _, room := range rooms {
		select {
		case <-room.closed:
		case <-ctx.Done():
			s.closeSockets()
			return ctx.Err()
		}
	}
	return nil
}

func (s *Service) Draining() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.draining
}

func (s *Service) closeSockets() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopped = true
	for c := range s.sockets {
		c.stop(restarting)
	}
}

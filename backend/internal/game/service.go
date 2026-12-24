package game

import (
	"errors"
	"log/slog"
	"maps"
	"slices"
	"sync"

	"github.com/google/uuid"
)

const codeAttempts = 5

type Service struct {
	rooms   RoomDirectory
	store   Store
	results Results
	cfg     Config
	log     *slog.Logger

	mu          sync.Mutex
	connections map[uuid.UUID]int
	sockets     map[*socket]struct{}
	open        map[*Room]struct{}
	draining    bool
	stopped     bool

	quickMu sync.Mutex
	quick   *Room
}

func NewService(st Store, res Results, cfg Config, log *slog.Logger) *Service {
	return &Service{
		rooms:       NewMemoryDirectory(cfg.MaxRooms),
		store:       st,
		results:     res,
		cfg:         cfg,
		log:         log,
		connections: make(map[uuid.UUID]int),
		sockets:     make(map[*socket]struct{}),
		open:        make(map[*Room]struct{}),
	}
}

func (s *Service) CreatePrivateRoom(host uuid.UUID) (string, error) {
	room, err := s.openRoom(func(code string) *Room { return NewRoom(code, host, s.store, s.results, s.cfg, s.log) })
	if err != nil {
		return "", err
	}
	return room.Code(), nil
}

func (s *Service) QuickRace() (RoomInfo, error) {
	s.quickMu.Lock()
	defer s.quickMu.Unlock()
	if s.quick == nil || !s.quick.HasSpace() {
		room, err := s.openRoom(func(code string) *Room { return NewPublicRoom(code, s.store, s.results, s.cfg, s.log) })
		if err != nil {
			return RoomInfo{}, err
		}
		s.quick = room
	}
	return s.quick.Info()
}

func (s *Service) openRoom(newRoom func(code string) *Room) (*Room, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.draining {
		return nil, ErrDraining
	}
	for range codeAttempts {
		code := NewRoomCode()
		room := newRoom(code)
		err := s.rooms.Create(room)
		if errors.Is(err, ErrCodeTaken) {
			continue
		}
		if err != nil {
			return nil, err
		}
		s.log.Info("room created", "room", code, "kind", room.kind())
		s.open[room] = struct{}{}
		go func() {
			room.Run()
			s.rooms.Remove(code)
			s.closed(room)
			s.log.Info("room closed", "room", code)
		}()
		return room, nil
	}
	return nil, ErrCodeTaken
}

func (s *Service) RoomInfo(code string) (RoomInfo, error) {
	room, err := s.lookup(code)
	if err != nil {
		return RoomInfo{}, err
	}
	if room.public {
		return RoomInfo{}, ErrRoomNotFound
	}
	info, err := room.Info()
	return info, closedIsNotFound(err)
}

func (s *Service) AcquireConnection(playerID uuid.UUID) (release func(), ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.connections[playerID] >= s.cfg.MaxConnectionsPerPlayer {
		return nil, false
	}
	s.connections[playerID]++
	return sync.OnceFunc(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.connections[playerID]--
		if s.connections[playerID] == 0 {
			delete(s.connections, playerID)
		}
	}), true
}

func (s *Service) Rename(playerID uuid.UUID, nickname string) {
	for _, c := range s.socketsOf(playerID) {
		c.rename(nickname)
	}
}

func (s *Service) SignOut(playerID uuid.UUID) {
	for _, c := range s.socketsOf(playerID) {
		c.signOut()
	}
}

func (s *Service) socketsOf(playerID uuid.UUID) []*socket {
	s.mu.Lock()
	defer s.mu.Unlock()
	var open []*socket
	for c := range s.sockets {
		if c.member.PlayerID == playerID {
			open = append(open, c)
		}
	}
	return open
}

func (s *Service) closed(room *Room) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.open, room)
}

func (s *Service) openRooms() []*Room {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.draining = true
	return slices.Collect(maps.Keys(s.open))
}

func (s *Service) addSocket(c *socket) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return false
	}
	s.sockets[c] = struct{}{}
	return true
}

func (s *Service) removeSocket(c *socket) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sockets, c)
}

func (s *Service) join(code string, m Member, c Client) (*Room, error) {
	room, err := s.lookup(code)
	if err != nil {
		return nil, err
	}
	if err := room.Join(m, c); err != nil {
		return nil, closedIsNotFound(err)
	}
	return room, nil
}

func (s *Service) lookup(code string) (*Room, error) {
	code, ok := NormalizeCode(code)
	if !ok {
		return nil, ErrRoomNotFound
	}
	return s.rooms.Lookup(code)
}

func closedIsNotFound(err error) error {
	if errors.Is(err, ErrRoomClosed) {
		return ErrRoomNotFound
	}
	return err
}

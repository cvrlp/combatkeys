package game

import (
	"errors"
	"sync"
)

var (
	ErrRoomNotFound = errors.New("game: room not found")
	ErrCodeTaken    = errors.New("game: room code taken")
	ErrServerFull   = errors.New("game: too many rooms")
)

type RoomDirectory interface {
	Create(r *Room) error
	Lookup(code string) (*Room, error)
	Remove(code string)
}

type MemoryDirectory struct {
	capacity int

	mu    sync.Mutex
	rooms map[string]*Room
}

func NewMemoryDirectory(capacity int) *MemoryDirectory {
	return &MemoryDirectory{capacity: capacity, rooms: make(map[string]*Room)}
}

func (d *MemoryDirectory) Create(r *Room) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.rooms) >= d.capacity {
		return ErrServerFull
	}
	if _, taken := d.rooms[r.Code()]; taken {
		return ErrCodeTaken
	}
	d.rooms[r.Code()] = r
	return nil
}

func (d *MemoryDirectory) Lookup(code string) (*Room, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	r, ok := d.rooms[code]
	if !ok {
		return nil, ErrRoomNotFound
	}
	return r, nil
}

func (d *MemoryDirectory) Remove(code string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.rooms, code)
}

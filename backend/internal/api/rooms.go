package api

import (
	"errors"
	"net/http"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/game"
)

func (s *server) CreateRoom(w http.ResponseWriter, r *http.Request) {
	p, ok := s.requirePlayer(w, r)
	if !ok {
		return
	}
	code, err := s.games.CreatePrivateRoom(p.ID)
	if err != nil {
		s.roomError(w, r, err)
		return
	}
	info, err := s.games.RoomInfo(code)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toAPIRoom(info))
}

func (s *server) FindQuickRace(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requirePlayer(w, r); !ok {
		return
	}
	info, err := s.games.QuickRace()
	if err != nil {
		s.roomError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toAPIRoom(info))
}

func (s *server) roomError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, game.ErrServerFull):
		writeError(w, http.StatusServiceUnavailable, apigen.ErrorCodeServerFull, "too many rooms are open; try again in a few minutes")
	case errors.Is(err, game.ErrDraining):
		writeError(w, http.StatusServiceUnavailable, apigen.ErrorCodeServerRestarting, "the server is restarting; try again in a minute")
	default:
		s.internalError(w, r, err)
	}
}

func (s *server) GetRoom(w http.ResponseWriter, r *http.Request, code string) {
	info, err := s.games.RoomInfo(code)
	if errors.Is(err, game.ErrRoomNotFound) {
		writeError(w, http.StatusNotFound, apigen.ErrorCodeRoomNotFound, "no room with this code")
		return
	}
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toAPIRoom(info))
}

func toAPIRoom(info game.RoomInfo) apigen.Room {
	room := apigen.Room{Code: info.Code, Players: info.Players, MaxPlayers: info.MaxPlayers}
	if info.Host != "" {
		room.Host = &info.Host
	}
	return room
}

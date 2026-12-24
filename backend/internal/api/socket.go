package api

import (
	"net/http"

	"github.com/coder/websocket"

	"github.com/cvrlp/combatkeys/backend/internal/api/apigen"
	"github.com/cvrlp/combatkeys/backend/internal/game"
	"github.com/cvrlp/combatkeys/backend/internal/rating"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

func (s *server) OpenRaceSocket(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") != s.cfg.WebOrigin {
		writeError(w, http.StatusForbidden, apigen.ErrorCodeForbiddenOrigin, "races can only be opened from the CombatKeys site")
		return
	}
	p, ok := s.requirePlayer(w, r)
	if !ok {
		return
	}
	release, ok := s.games.AcquireConnection(p.ID)
	if !ok {
		writeError(w, http.StatusTooManyRequests, apigen.ErrorCodeTooManyConnections, "too many races are open; close another tab first")
		return
	}
	defer release()
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{s.cfg.WebOrigin}})
	if err != nil {
		return
	}
	s.games.Serve(r.Context(), conn, toMember(p))
}

func toMember(p store.Player) game.Member {
	m := game.Member{PlayerID: p.ID, Nickname: p.Nickname, Guest: p.Kind == store.KindGuest}
	if p.RatedRaces >= rating.PlacementRaces {
		m.Title, m.Rating = rating.TitleOf(p.RaceRating), rating.Shown(p.RaceRating)
	}
	return m
}

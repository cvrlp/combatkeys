package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
	"github.com/cvrlp/combatkeys/backend/internal/game"
	"github.com/cvrlp/combatkeys/backend/internal/rating"
	"github.com/cvrlp/combatkeys/backend/internal/results"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

const (
	exitDone   = 0
	exitFailed = 1
	exitUsage  = 2

	slowerPercent = 10
)

const usage = `usage: testraces [-races N] NAME NAME...

Saves N finished quick races between the accounts, 10 unless you say how many.
In every race they place in the order you name them. Only for test databases.
`

var personGaps = []int64{70, 110, 85, 160, 75, 130, 95}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], os.Getenv, os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	races, names, err := parse(args)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "testraces: %v\n\n%s", err, usage)
		return exitUsage
	}
	if err := saveRaces(ctx, getenv, races, names); err != nil {
		_, _ = fmt.Fprintln(stderr, "testraces:", err)
		return exitFailed
	}
	_, _ = fmt.Fprintf(stdout, "saved %d races\n", races)
	return exitDone
}

func parse(args []string) (races int, names []string, err error) {
	flags := flag.NewFlagSet("testraces", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.IntVar(&races, "races", rating.PlacementRaces, "")
	if err := flags.Parse(args); err != nil {
		return 0, nil, err
	}
	if races < 1 {
		return 0, nil, errors.New("save at least one race")
	}
	if flags.NArg() < 2 {
		return 0, nil, errors.New("a race needs at least two accounts")
	}
	return races, flags.Args(), nil
}

func saveRaces(ctx context.Context, getenv func(string) string, races int, names []string) error {
	if !strings.HasPrefix(getenv("FIREBASE_PROJECT_ID"), "demo-") {
		return errors.New("FIREBASE_PROJECT_ID must start with demo-, because made-up races don't belong in a real database")
	}
	url := getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is not set")
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()
	st := store.New(pool)
	service := results.New(st)

	ids, err := accountIDs(ctx, st, names)
	if err != nil {
		return err
	}
	text, err := st.RandomText(ctx, "")
	if err != nil {
		return fmt.Errorf("pick a text: %w", err)
	}
	for range races {
		race, err := newRace(text, ids, time.Now())
		if err != nil {
			return err
		}
		if err := service.SaveRace(ctx, race); err != nil {
			return err
		}
	}
	return nil
}

func accountIDs(ctx context.Context, st *store.Store, names []string) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	for _, name := range names {
		profile, err := st.Profile(ctx, name)
		if errors.Is(err, store.ErrNotFound) {
			return nil, fmt.Errorf("no account is named %q", name)
		}
		if err != nil {
			return nil, err
		}
		if slices.Contains(ids, profile.Player.ID) {
			return nil, fmt.Errorf("%s is named twice", profile.Player.Nickname)
		}
		ids = append(ids, profile.Player.ID)
	}
	return ids, nil
}

func newRace(text store.Text, ids []uuid.UUID, finishedAt time.Time) (store.NewRace, error) {
	race := store.NewRace{
		ID:           uuid.New(),
		RoomCode:     game.NewRoomCode(),
		Kind:         "public",
		TextID:       text.ID,
		RulesVersion: engine.RulesVersion,
		FinishedAt:   finishedAt,
	}
	var longest int64
	for i, id := range ids {
		events := typed(text.Body, int64(100+i*slowerPercent))
		state, err := engine.Replay(text.Body, events)
		if err != nil {
			return store.NewRace{}, err
		}
		stats := engine.ComputeStats(state)
		longest = max(longest, stats.DurationMs)
		race.Participants = append(race.Participants, store.NewRaceParticipant{
			PlayerID: id,
			Position: i + 1,
			Stats:    stats,
			Events:   events,
		})
	}
	race.StartedAt = finishedAt.Add(-time.Duration(longest) * time.Millisecond)
	return race, nil
}

func typed(body string, pacePercent int64) []engine.Keystroke {
	events := make([]engine.Keystroke, len(body))
	var t int64
	for i := range len(body) {
		if i > 0 {
			t += personGaps[i%len(personGaps)] * pacePercent / 100
		}
		events[i] = engine.Keystroke{Key: body[i : i+1], T: t}
	}
	return events
}

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"text/tabwriter"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cvrlp/combatkeys/backend/internal/account"
	"github.com/cvrlp/combatkeys/backend/internal/admin"
	"github.com/cvrlp/combatkeys/backend/internal/store"
)

const (
	exitDone   = 0
	exitFailed = 1
	exitUsage  = 2

	defaultRecent = 20
	maxRecent     = 1000
)

const usage = `usage: task admin -- COMMAND

  ban NAME            sign the account out everywhere and keep it out
  unban NAME          let the account back in
  remove-result ID    take a result off the leaderboards
  restore-result ID   put a removed result back on the leaderboards
  clear-details NAME  empty the account's bio and links
  recent [N]          list the accounts' newest N results, 20 unless you say how many
  rescore             work out the consistency and cheat check of older results
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], os.Getenv, os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	cmd, err := parse(args)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "admin: %v\n\n%s", err, usage)
		return exitUsage
	}
	if err := cmd.run(ctx, getenv, stdout, stderr); err != nil {
		_, _ = fmt.Fprintln(stderr, "admin:", err)
		return exitFailed
	}
	return exitDone
}

type command struct {
	usesFirebase bool
	do           func(ctx context.Context, a *admin.Admin, stdout, stderr io.Writer) error
}

func (c command) run(ctx context.Context, getenv func(string) string, stdout, stderr io.Writer) error {
	cfg, err := loadConfig(getenv, c.usesFirebase)
	if err != nil {
		return err
	}
	var accounts admin.Accounts
	if c.usesFirebase {
		if accounts, err = account.NewFirebase(ctx, cfg.firebase); err != nil {
			return err
		}
	}
	pool, err := pgxpool.New(ctx, cfg.databaseURL)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()
	return c.do(ctx, admin.New(store.New(pool), accounts, time.Now), stdout, stderr)
}

func parse(args []string) (command, error) {
	if len(args) == 0 {
		return command{}, errors.New("no command")
	}
	name, args := args[0], args[1:]
	switch name {
	case "ban":
		return withFirebase(args, "banned", (*admin.Admin).Ban)
	case "unban":
		return withFirebase(args, "unbanned", (*admin.Admin).Unban)
	case "clear-details":
		username, err := one(args, "NAME")
		return command{do: func(ctx context.Context, a *admin.Admin, stdout, _ io.Writer) error {
			return report(stdout, a.ClearDetails(ctx, username), "cleared the bio and links of %s\n", username)
		}}, err
	case "remove-result":
		return withResult(args, "removed %s from the leaderboards\n", (*admin.Admin).RemoveResult)
	case "restore-result":
		return withResult(args, "put %s back on the leaderboards\n", (*admin.Admin).RestoreResult)
	case "recent":
		limit, err := recentLimit(args)
		return command{do: func(ctx context.Context, a *admin.Admin, stdout, _ io.Writer) error {
			entries, err := a.Recent(ctx, limit)
			if err != nil {
				return err
			}
			return printRecent(stdout, entries)
		}}, err
	case "rescore":
		if len(args) > 0 {
			return command{}, errors.New("rescore takes nothing after it")
		}
		return command{do: func(ctx context.Context, a *admin.Admin, stdout, _ io.Writer) error {
			n, err := a.Rescore(ctx)
			return report(stdout, err, "results checked: %d\n", n)
		}}, nil
	}
	return command{}, fmt.Errorf("unknown command %q", name)
}

func withFirebase(args []string, done string, act func(*admin.Admin, context.Context, string) error) (command, error) {
	username, err := one(args, "NAME")
	return command{usesFirebase: true, do: func(ctx context.Context, a *admin.Admin, stdout, stderr io.Writer) error {
		err := act(a, ctx, username)
		if errors.Is(err, account.ErrNoUser) {
			_, _ = fmt.Fprintf(stderr, "note: Firebase has no user for %s, so nothing changed there\n", username)
			err = nil
		}
		return report(stdout, err, "%s %s\n", done, username)
	}}, err
}

func withResult(args []string, done string, act func(*admin.Admin, context.Context, uuid.UUID) error) (command, error) {
	arg, err := one(args, "ID")
	if err != nil {
		return command{}, err
	}
	id, err := uuid.Parse(arg)
	if err != nil {
		return command{}, fmt.Errorf("%q isn't a result ID", arg)
	}
	return command{do: func(ctx context.Context, a *admin.Admin, stdout, _ io.Writer) error {
		return report(stdout, act(a, ctx, id), done, id)
	}}, nil
}

func one(args []string, what string) (string, error) {
	if len(args) != 1 {
		return "", fmt.Errorf("this command needs exactly one %s", what)
	}
	return args[0], nil
}

func recentLimit(args []string) (int, error) {
	if len(args) == 0 {
		return defaultRecent, nil
	}
	arg, err := one(args, "N")
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(arg)
	if err != nil || n < 1 || n > maxRecent {
		return 0, fmt.Errorf("the number of results must be from 1 to %d", maxRecent)
	}
	return n, nil
}

func report(stdout io.Writer, err error, format string, args ...any) error {
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, format, args...)
	return err
}

func printRecent(stdout io.Writer, entries []store.RecentEntry) error {
	table := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(table, "ID\tTIME\tNAME\tTEST\tWPM\tACCURACY\tCONSISTENCY\tCHECK\tREMOVED")
	for _, e := range entries {
		r := e.Result
		consistency, check, removed := "-", "unchecked", "no"
		if r.Consistency != nil {
			consistency = fmt.Sprintf("%.1f%%", *r.Consistency)
		}
		if r.CheatCheck != nil {
			check = *r.CheatCheck
		}
		if r.RemovedAt != nil {
			removed = "yes"
		}
		_, _ = fmt.Fprintf(table, "%s\t%s\t%s\t%s %d\t%.1f\t%.1f%%\t%s\t%s\t%s\n",
			r.ID, r.CreatedAt.Local().Format("2006-01-02 15:04"), e.Name, r.Mode, *r.TestLength, r.Wpm, r.Accuracy*100, consistency, check, removed)
	}
	return table.Flush()
}

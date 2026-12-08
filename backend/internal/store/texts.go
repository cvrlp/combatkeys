package store

import (
	"context"
	"fmt"
	"strings"

	"github.com/cvrlp/combatkeys/backend/internal/content"
	"github.com/cvrlp/combatkeys/backend/internal/store/dbgen"
)

type Text = dbgen.Text

func (s *Store) SyncTexts(ctx context.Context, texts []content.Text) error {
	return s.inTx(ctx, func(q *dbgen.Queries) error {
		ids := make([]string, 0, len(texts))
		for _, text := range texts {
			err := q.UpsertText(ctx, dbgen.UpsertTextParams{
				ID:        text.ID,
				Body:      text.Body,
				Source:    text.Source,
				License:   text.License,
				WordCount: int32(len(strings.Fields(text.Body))),
			})
			if err != nil {
				return fmt.Errorf("save text %s: %w", text.ID, err)
			}
			ids = append(ids, text.ID)
		}
		return q.DeactivateTextsExcept(ctx, ids)
	})
}

func (s *Store) RandomText(ctx context.Context, excludeID string) (Text, error) {
	text, err := s.queries.RandomText(ctx, excludeID)
	return text, notFound(err)
}

func (s *Store) TextByID(ctx context.Context, id string) (Text, error) {
	text, err := s.queries.TextByID(ctx, id)
	return text, notFound(err)
}

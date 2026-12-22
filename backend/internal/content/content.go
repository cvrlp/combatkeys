package content

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/cvrlp/combatkeys/backend/internal/engine"
)

//go:embed texts.json
var textsJSON []byte

type Text struct {
	ID      string `json:"id"`
	Body    string `json:"body"`
	Source  string `json:"source"`
	License string `json:"license"`
}

func Load() ([]Text, error) {
	return parse(textsJSON)
}

func parse(data []byte) ([]Text, error) {
	var texts []Text
	if err := json.Unmarshal(data, &texts); err != nil {
		return nil, fmt.Errorf("content: parse texts.json: %w", err)
	}
	if len(texts) == 0 {
		return nil, errors.New("content: texts.json has no texts")
	}
	for _, text := range texts {
		if err := engine.ValidateText(text.Body); err != nil {
			return nil, fmt.Errorf("content: text %s: %w", text.ID, err)
		}
	}
	return texts, nil
}

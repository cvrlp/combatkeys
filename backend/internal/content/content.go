package content

import (
	_ "embed"
	"encoding/json"
	"fmt"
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
	var texts []Text
	if err := json.Unmarshal(textsJSON, &texts); err != nil {
		return nil, fmt.Errorf("content: parse texts.json: %w", err)
	}
	return texts, nil
}

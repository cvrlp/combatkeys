package account

import (
	"errors"
	"strings"
)

type Settings struct {
	ProjectID      string
	ServiceAccount string
	EmulatorHost   string
}

func LoadSettings(getenv func(string) string) (Settings, error) {
	s := Settings{
		ProjectID:      getenv("FIREBASE_PROJECT_ID"),
		ServiceAccount: getenv("FIREBASE_SERVICE_ACCOUNT"),
		EmulatorHost:   getenv("FIREBASE_AUTH_EMULATOR_HOST"),
	}
	switch {
	case s.ProjectID == "":
		return Settings{}, errors.New("FIREBASE_PROJECT_ID is not set")
	case s.EmulatorHost == "" && s.ServiceAccount == "":
		return Settings{}, errors.New("FIREBASE_SERVICE_ACCOUNT is not set, and it's needed unless FIREBASE_AUTH_EMULATOR_HOST is")
	case s.EmulatorHost != "" && s.ServiceAccount != "":
		return Settings{}, errors.New("FIREBASE_AUTH_EMULATOR_HOST and FIREBASE_SERVICE_ACCOUNT can't both be set")
	case s.EmulatorHost != "" && !strings.HasPrefix(s.ProjectID, "demo-"):
		return Settings{}, errors.New("FIREBASE_AUTH_EMULATOR_HOST is set, so FIREBASE_PROJECT_ID must start with demo-")
	}
	return s, nil
}

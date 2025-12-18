package cli

import (
	"github.com/dylst/gator/internal/config"
	"github.com/dylst/gator/internal/database"
)

type State struct {
	Db *database.Queries
	Config *config.Config
}
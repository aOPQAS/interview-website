package deps

import (
	"github.com/BackendTigr/Backend2/internal/pgsql"
	"github.com/BackendTigr/Backend2/internal/tgnotifier"
)

type Deps struct {
	PG *pgsql.Client
	TG *tgnotifier.TelegramNotifier
}

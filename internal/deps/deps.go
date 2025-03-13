package deps

import "github.com/BackendTigr/Backend2/internal/pgsql"

type Deps struct {
	PG *pgsql.Client
}

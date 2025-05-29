package deps

import (
	"github.com/BackendTigr/Backend2/internal/career"
	"github.com/BackendTigr/Backend2/internal/pgsql"
	"github.com/BackendTigr/Backend2/internal/picture"
	"github.com/BackendTigr/Backend2/internal/tgnotifier"
)

type Deps struct {
	PG        *pgsql.Client
	TG        *tgnotifier.TelegramNotifier
	PicSvc    *picture.PictureService
	CareerSvc *career.CareerRecommendationsService
}

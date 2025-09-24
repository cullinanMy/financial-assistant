package handler

import (
	"log/slog"

	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/tools/router"
	"gitlab.yurtal.tech/company/hisobai/internal/config"
	"gitlab.yurtal.tech/company/hisobai/internal/service"
)

type Handler struct {
	logger  *slog.Logger
	service service.I
	cfg     *config.Config
}

func (h *Handler) Register(router *router.Router[*core.RequestEvent]) {
	api := router.Group("/api/v1")
	{
		financial := api.Group("/financial")
		{
			financial.POST("/summary", h.GetFinancialSummary)
		}
		temporary := api.Group("/temporary")
		{
			temporary.POST("/update-all-isTourDone", h.UpdateAllIsTourDone)
			temporary.POST("/updateWhen", h.updateWhen)
		}
	}
}

func NewHandler(logger *slog.Logger, service service.I, cfg *config.Config) *Handler {
	return &Handler{
		logger:  logger,
		service: service,
		cfg:     cfg,
	}
}

package service

import (
	"exam/internal/config"
	"exam/internal/model"
	"exam/internal/store"
	"exam/pkg/logger"
)

type Service struct {
	store         store.Store
	log           *logger.Logger
	cfg           *config.Config
	pendingAudits map[string]*model.RequestScope
}

func New(st store.Store, log *logger.Logger, cfg *config.Config) *Service {
	return &Service{store: st, log: log, cfg: cfg, pendingAudits: make(map[string]*model.RequestScope)}
}

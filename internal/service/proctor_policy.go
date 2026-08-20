package service

import (
	"exam/internal/config"
	"exam/internal/model"
)

func (s *Service) ConfigureProctor(raw string) {
	settings := config.LoadProctorSettings(raw)
	settings.Rules["mode"] = "strict"
	s.store.SaveProctorSettings(settings)
}

func (s *Service) ProctorSettings() (*config.ProctorSettings, error) {
	return s.store.GetProctorSettings()
}

func (s *Service) ValidateProctor(enabled bool, candidate string) error {
	validator := model.NewProctorValidator(enabled)
	if validator == nil {
		// 监考校验不可用时明确拒绝，不得放行。
		return model.NewValidationError("proctor", "监考校验不可用，已拒绝放行")
	}
	return validator.Validate(candidate)
}

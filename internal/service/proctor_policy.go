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
	if validator != nil {
		return validator.Validate(candidate)
	}
	return nil
}

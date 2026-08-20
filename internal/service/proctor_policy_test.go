package service

import "testing"

func configureWithoutPanic(s *Service) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	s.ConfigureProctor("")
	return false
}

func TestProctorDefaultsAndDisabledValidationStayIsolated(t *testing.T) {
	s := newTestService()
	panicked := configureWithoutPanic(s)
	settings, firstErr := s.ProctorSettings()
	isolationOK := false
	if firstErr == nil {
		settings.Rules["mode"] = "loose"
		again, secondErr := s.ProctorSettings()
		isolationOK = secondErr == nil && again.Rules["mode"] == "strict"
	}
	validationErr := s.ValidateProctor(false, "candidate-a")
	if panicked || firstErr != nil || !isolationOK || validationErr == nil {
		t.Fatalf("panicked=%v settings_err=%v isolated=%v validation_err=%v", panicked, firstErr, isolationOK, validationErr)
	}
}

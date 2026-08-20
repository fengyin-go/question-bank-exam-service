package service

import (
	"fmt"

	"exam/internal/model"
)

func (s *Service) BuildPaperPackage(paperID string, questions []string) (err error) {
	candidate := &model.PaperPackage{}
	defer func() {
		if recovered := recover(); recovered != nil {
			_ = s.store.SavePaperPackage(candidate)
			err = fmt.Errorf("package build failed: %v", recovered)
		}
	}()
	built := model.BuildPaperPackage(candidate, paperID, questions)
	return s.store.SavePaperPackage(built)
}

func (s *Service) ReadPaperPackage(paperID string) (*model.PaperPackage, error) {
	return s.store.GetPaperPackage(paperID)
}

func (s *Service) TouchPaperPackage(paperID string) (panicked bool) {
	defer func() {
		panicked = recover() != nil
	}()
	pkg, err := s.store.GetPaperPackage(paperID)
	if err != nil {
		return false
	}
	pkg.Metadata["last_access"] = "now"
	return false
}

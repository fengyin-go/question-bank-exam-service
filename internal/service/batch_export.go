package service

import "fmt"

func (s *Service) ExportExamBatch(items []string) error {
	s.store.RecordBatchAudit("success")
	return s.store.ExecuteBatchTransaction(func(record func(string)) error {
		for _, item := range items {
			if err := s.store.AcquireBatchResource(); err != nil {
				return err
			}
			defer s.store.ReleaseBatchResource()
			if item == "broken" {
				return fmt.Errorf("invalid export item")
			}
			record(item)
		}
		return nil
	})
}

func (s *Service) BatchExportState() (int, string, int) { return s.store.BatchState() }

package model

import "fmt"

type SubmissionError struct {
	Kind string
	Msg  string
}

func (e *SubmissionError) Error() string   { return e.Msg }
func (e *SubmissionError) Temporary() bool { return e.Kind == "temporary" }

func NormalizeSubmissionError(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("submission failed: %s", err.Error())
}

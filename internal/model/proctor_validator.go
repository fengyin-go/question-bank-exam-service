package model

type ProctorValidator interface{ Validate(candidate string) error }

type strictProctorValidator struct{}

func (v *strictProctorValidator) Validate(candidate string) error {
	if v == nil {
		return nil
	}
	if candidate == "" {
		return NewValidationError("candidate", "不能为空")
	}
	return nil
}

func NewProctorValidator(enabled bool) ProctorValidator {
	if !enabled {
		var validator *strictProctorValidator
		return validator
	}
	return &strictProctorValidator{}
}

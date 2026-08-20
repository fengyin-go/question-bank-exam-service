package model

// ProctorValidator 对考生进行监考校验。
type ProctorValidator interface{ Validate(candidate string) error }

type strictProctorValidator struct{}

func (v *strictProctorValidator) Validate(candidate string) error {
	if candidate == "" {
		return NewValidationError("candidate", "不能为空")
	}
	return nil
}

// NewProctorValidator 在 enabled 为 true 时返回严格校验器；否则返回 nil 接口，
// 表示监考校验不可用，由调用方拒绝放行（不得返回 typed nil 导致误判为可用）。
func NewProctorValidator(enabled bool) ProctorValidator {
	if !enabled {
		return nil
	}
	return &strictProctorValidator{}
}

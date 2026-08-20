package model

const (
	DeliveryProcessing = "processing"
	DeliverySucceeded  = "succeeded"
)

type DeliveryAttempt struct {
	ExamID  string
	Version int
	Status  string
}

func CanApplyDelivery(current, next *DeliveryAttempt) bool {
	return current == nil || next.ExamID == current.ExamID
}

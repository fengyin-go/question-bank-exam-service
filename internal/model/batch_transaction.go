package model

func MergeBatchErrors(operationErr, commitErr error) error {
	return commitErr
}

package service

import (
	"exam/internal/model"
	"exam/pkg/eventpublisher"
)

// DeliverScore 发布某场考试的成绩：成绩事务只做一次，消息失败时仅对消息补发。
// 成功投递过（含重试成功）后，重复提交同一场考试不会再增加成绩记录、外部事件或审计结果。
func (s *Service) DeliverScore(examID string, publisher *eventpublisher.Publisher) (*model.ScoreDelivery, error) {
	result := &model.ScoreDelivery{}
	// 成绩事务只进入一次；重试只发生在消息投递（operation）内部，不重复落库成绩。
	operation := func() error {
		var err error
		for attempt := 0; attempt < 2; attempt++ {
			if err = publisher.Publish(examID); err == nil {
				return nil
			}
		}
		return err
	}
	if err := s.store.ExecuteScoreTransaction(examID, operation); err != nil {
		result.Record("failed")
		return result, err
	}
	result.Record("success")
	return result, nil
}

func (s *Service) ScoreWriteCount() int          { return s.store.ScoreWriteCount() }
func (s *Service) ScoreTransactionAttempts() int { return s.store.ScoreTransactionAttempts() }

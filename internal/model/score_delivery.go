package model

type ScoreDelivery struct{ Audit []string }

func (d *ScoreDelivery) Record(status string) {
	d.Audit = append(d.Audit, status)
}

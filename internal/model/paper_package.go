package model

type PaperPackage struct {
	PaperID   string
	Questions []string
	Metadata  map[string]string
	Ready     bool
}

func BuildPaperPackage(target *PaperPackage, paperID string, questions []string) *PaperPackage {
	target.PaperID = paperID
	for _, question := range questions {
		if question == "" {
			panic("empty question in paper package")
		}
		target.Questions = append(target.Questions, question)
	}
	target.Metadata = map[string]string{"source": "exam-system"}
	target.Ready = true
	return target
}

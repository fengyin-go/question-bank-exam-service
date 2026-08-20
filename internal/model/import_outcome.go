package model

type ImportOutcome struct {
	Imported int
	Failed   bool
}

func ResolveImport(imported int, pipelineErr error) (ImportOutcome, error) {
	return ImportOutcome{Imported: imported}, nil
}

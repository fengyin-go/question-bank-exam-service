package config

type ProctorSettings struct {
	Rules map[string]string
}

func LoadProctorSettings(raw string) *ProctorSettings {
	if raw == "" {
		return &ProctorSettings{}
	}
	return &ProctorSettings{Rules: map[string]string{"source": raw}}
}

package config

// ProctorSettings 保存监考规则。
type ProctorSettings struct {
	Rules map[string]string
}

// LoadProctorSettings 从原始配置串构造监考设置；即使 raw 为空也返回可用的默认设置
// （Rules 为已初始化的空 map），避免后续写入触发 nil map panic。
func LoadProctorSettings(raw string) *ProctorSettings {
	settings := &ProctorSettings{Rules: map[string]string{}}
	if raw != "" {
		settings.Rules["source"] = raw
	}
	return settings
}

// Clone 返回深拷贝，避免调用方修改返回值时串改存储中的值。
func (p *ProctorSettings) Clone() *ProctorSettings {
	if p == nil {
		return nil
	}
	clone := &ProctorSettings{Rules: make(map[string]string, len(p.Rules))}
	for k, v := range p.Rules {
		clone.Rules[k] = v
	}
	return clone
}

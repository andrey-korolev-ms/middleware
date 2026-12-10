package domain

func ExtractString(m map[string]any, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func ExtractNumber(m map[string]any, key string) int {
	if v, ok := m[key].(float64); ok {
		return int(v)
	}
	return 0
}

func ExtractProjectName(m map[string]any) string {
	if p, ok := m["project"].(map[string]any); ok {
		if name, ok := p["path_with_namespace"].(string); ok {
			return name
		}
	}
	return "unknown-project"
}

func ExtractUserName(m map[string]any) string {
	if u, ok := m["user"].(map[string]any); ok {
		if name, ok := u["username"].(string); ok {
			return name
		}
	}
	return "unknown-user"
}

func ExtractObjectAttr(m map[string]any, titleKey, urlKey string) (title, url string) {
	if oa, ok := m["object_attributes"].(map[string]any); ok {
		if t, ok := oa[titleKey].(string); ok {
			title = t
		}
		if u, ok := oa[urlKey].(string); ok {
			url = u
		}
	}
	return
}

func ExtractObjectAttrString(m map[string]any, key string) string {
	if oa, ok := m["object_attributes"].(map[string]any); ok {
		if v, ok := oa[key].(string); ok {
			return v
		}
	}
	return ""
}

func Truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}

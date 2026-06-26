package utils

func StrFromPtr(p *string) string {
	if p == nil {
		return ""
	}

	return *p
}

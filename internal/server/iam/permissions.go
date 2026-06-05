package iam

func SameStringSet(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	seen := map[string]int{}
	for _, item := range left {
		seen[item]++
	}
	for _, item := range right {
		seen[item]--
	}
	for _, value := range seen {
		if value != 0 {
			return false
		}
	}
	return true
}

func UnknownPermissionCodes(codes, allowed []string) []string {
	allowedSet := map[string]struct{}{}
	for _, code := range allowed {
		allowedSet[code] = struct{}{}
	}
	unknown := []string{}
	for _, code := range codes {
		if _, ok := allowedSet[code]; !ok {
			unknown = append(unknown, code)
		}
	}
	return unknown
}

func HasPermission(permissions []string, permission string) bool {
	for _, code := range permissions {
		if code == permission {
			return true
		}
	}
	return false
}

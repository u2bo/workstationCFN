package identity

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

func ResolveRole(ctx context.Context, store *Store, providerID string, claims ExternalIdentityClaims, defaultRoleID string) (ResolvedRole, error) {
	if store == nil {
		return ResolvedRole{}, ErrAccessDenied
	}
	mappings, err := store.ListEnabledMappings(ctx, providerID)
	if err != nil {
		return ResolvedRole{}, err
	}
	for _, mapping := range mappings {
		matched, err := mappingMatches(mapping, claims)
		if err != nil {
			return ResolvedRole{}, err
		}
		if !matched {
			continue
		}
		role, err := store.activeRole(ctx, mapping.RoleID)
		if err != nil {
			return ResolvedRole{}, err
		}
		if role.ID == "" {
			return ResolvedRole{}, ErrAccessDenied
		}
		role.MappingID = mapping.ID
		return role, nil
	}
	if strings.TrimSpace(defaultRoleID) == "" {
		return ResolvedRole{}, ErrAccessDenied
	}
	role, err := store.activeRole(ctx, defaultRoleID)
	if err != nil {
		return ResolvedRole{}, err
	}
	if role.ID == "" {
		return ResolvedRole{}, ErrAccessDenied
	}
	return role, nil
}

func mappingMatches(mapping RoleMapping, claims ExternalIdentityClaims) (bool, error) {
	values := claimValues(mapping, claims)
	for _, value := range values {
		matched, err := matchValue(mapping.MatchType, value, mapping.MatchValue)
		if err != nil {
			return false, err
		}
		if matched {
			return true, nil
		}
	}
	return false, nil
}

func claimValues(mapping RoleMapping, claims ExternalIdentityClaims) []string {
	switch mapping.MappingType {
	case "group":
		return claims.Groups
	case "claim", "attribute":
		if claims.RawClaims == nil {
			return nil
		}
		return anyStrings(claims.RawClaims[mapping.SourceKey])
	default:
		return nil
	}
}

func anyStrings(value any) []string {
	switch typed := value.(type) {
	case string:
		return []string{typed}
	case []string:
		return typed
	case []any:
		values := make([]string, 0, len(typed))
		for _, item := range typed {
			if text, ok := item.(string); ok {
				values = append(values, text)
			}
		}
		return values
	default:
		return nil
	}
}

func matchValue(matchType, value, expected string) (bool, error) {
	switch matchType {
	case "equals":
		return value == expected, nil
	case "contains":
		return strings.Contains(value, expected), nil
	case "regex":
		matched, err := regexp.MatchString(expected, value)
		if err != nil {
			return false, fmt.Errorf("%w: invalid regex mapping", ErrValidation)
		}
		return matched, nil
	default:
		return false, fmt.Errorf("%w: invalid match type", ErrValidation)
	}
}

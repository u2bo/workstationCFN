package directory

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"strings"
	"time"

	ldap "github.com/go-ldap/ldap/v3"
)

type LDAPClient struct {
	DialTimeout time.Duration
}

func NewLDAPClient() LDAPClient {
	return LDAPClient{DialTimeout: 10 * time.Second}
}

func (c LDAPClient) SearchUser(ctx context.Context, settings Settings, username string) (UserEntry, error) {
	if err := ctx.Err(); err != nil {
		return UserEntry{}, err
	}
	conn, err := c.connect(settings)
	if err != nil {
		return UserEntry{}, err
	}
	defer conn.Close()
	if err := bindServiceAccount(conn, settings); err != nil {
		return UserEntry{}, err
	}
	filter, err := ApplyFilterTemplate(settings.UserFilter, map[string]string{"username": username})
	if err != nil {
		return UserEntry{}, err
	}
	result, err := conn.Search(ldap.NewSearchRequest(
		settings.UserBaseDN,
		ldap.ScopeWholeSubtree,
		ldap.NeverDerefAliases,
		2,
		0,
		false,
		filter,
		userSearchAttributes(settings),
		nil,
	))
	if err != nil {
		return UserEntry{}, err
	}
	switch len(result.Entries) {
	case 0:
		return UserEntry{}, ErrLDAPUserNotFound
	case 1:
		return ldapUserEntryFromSearchEntry(result.Entries[0], settings), nil
	default:
		return UserEntry{}, ErrLDAPMultipleUsers
	}
}

func (c LDAPClient) AuthenticateUser(ctx context.Context, settings Settings, userDN string, password string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if strings.TrimSpace(userDN) == "" || password == "" {
		return ErrInvalidCredentials
	}
	conn, err := c.connect(settings)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.Bind(userDN, password); err != nil {
		if ldap.IsErrorWithCode(err, ldap.LDAPResultInvalidCredentials) {
			return ErrInvalidCredentials
		}
		return err
	}
	return nil
}

func (c LDAPClient) ListGroups(ctx context.Context, settings Settings, userDN string) ([]GroupEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(settings.GroupBaseDN) == "" || strings.TrimSpace(settings.GroupFilter) == "" {
		return []GroupEntry{}, nil
	}
	conn, err := c.connect(settings)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	if err := bindServiceAccount(conn, settings); err != nil {
		return nil, err
	}
	filter, err := ApplyFilterTemplate(settings.GroupFilter, map[string]string{"user_dn": userDN})
	if err != nil {
		return nil, err
	}
	result, err := conn.Search(ldap.NewSearchRequest(
		settings.GroupBaseDN,
		ldap.ScopeWholeSubtree,
		ldap.NeverDerefAliases,
		0,
		0,
		false,
		filter,
		groupSearchAttributes(settings),
		nil,
	))
	if err != nil {
		return nil, err
	}
	groups := make([]GroupEntry, 0, len(result.Entries))
	for _, entry := range result.Entries {
		groups = append(groups, ldapGroupEntryFromSearchEntry(entry, settings))
	}
	return groups, nil
}

func (c LDAPClient) TestConnection(ctx context.Context, settings Settings) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	conn, err := c.connect(settings)
	if err != nil {
		return err
	}
	defer conn.Close()
	return bindServiceAccount(conn, settings)
}

func (c LDAPClient) connect(settings Settings) (*ldap.Conn, error) {
	serverURL := strings.TrimSpace(settings.ServerURL)
	if serverURL == "" {
		return nil, fmt.Errorf("%w: ldap server url is required", ErrDirectoryUnavailable)
	}
	timeout := c.DialTimeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	tlsConfig := &tls.Config{InsecureSkipVerify: settings.TLSSkipVerify} //nolint:gosec
	conn, err := ldap.DialURL(
		serverURL,
		ldap.DialWithDialer(&net.Dialer{Timeout: timeout}),
		ldap.DialWithTLSConfig(tlsConfig),
	)
	if err != nil {
		return nil, err
	}
	if settings.StartTLSEnabled {
		if err := conn.StartTLS(tlsConfig); err != nil {
			conn.Close()
			return nil, err
		}
	}
	return conn, nil
}

func bindServiceAccount(conn *ldap.Conn, settings Settings) error {
	if strings.TrimSpace(settings.BindDN) == "" {
		return nil
	}
	if err := conn.Bind(settings.BindDN, settings.BindPassword); err != nil {
		return err
	}
	return nil
}

func ldapUserEntryFromSearchEntry(entry *ldap.Entry, settings Settings) UserEntry {
	if entry == nil {
		return UserEntry{}
	}
	username := firstLDAPAttribute(entry, settings.UsernameAttribute)
	return UserEntry{
		ExternalID:  entry.DN,
		DN:          entry.DN,
		Username:    username,
		DisplayName: firstLDAPAttribute(entry, settings.DisplayNameAttribute),
		Email:       firstLDAPAttribute(entry, settings.EmailAttribute),
	}
}

func ldapGroupEntryFromSearchEntry(entry *ldap.Entry, settings Settings) GroupEntry {
	if entry == nil {
		return GroupEntry{}
	}
	return GroupEntry{
		DN:   entry.DN,
		Name: firstLDAPAttribute(entry, settings.GroupNameAttribute),
	}
}

func userSearchAttributes(settings Settings) []string {
	return uniqueLDAPAttributes(settings.UsernameAttribute, settings.DisplayNameAttribute, settings.EmailAttribute)
}

func groupSearchAttributes(settings Settings) []string {
	return uniqueLDAPAttributes(settings.GroupNameAttribute)
}

func uniqueLDAPAttributes(values ...string) []string {
	seen := map[string]struct{}{}
	attributes := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		key := strings.ToLower(value)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		attributes = append(attributes, value)
	}
	return attributes
}

func firstLDAPAttribute(entry *ldap.Entry, attribute string) string {
	if entry == nil || strings.TrimSpace(attribute) == "" {
		return ""
	}
	values := entry.GetEqualFoldAttributeValues(attribute)
	if len(values) == 0 {
		return ""
	}
	return strings.TrimSpace(values[0])
}

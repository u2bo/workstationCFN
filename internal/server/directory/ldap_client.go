package directory

import (
	"context"
	"errors"
)

var (
	ErrLDAPUserNotFound  = errors.New("ldap user not found")
	ErrLDAPMultipleUsers = errors.New("ldap multiple users")
)

type Client interface {
	SearchUser(ctx context.Context, settings Settings, username string) (UserEntry, error)
	AuthenticateUser(ctx context.Context, settings Settings, userDN string, password string) error
	ListGroups(ctx context.Context, settings Settings, userDN string) ([]GroupEntry, error)
	TestConnection(ctx context.Context, settings Settings) error
}

type UserEntry struct {
	ExternalID       string
	DN               string
	Username         string
	DisplayName      string
	Email            string
	PrimaryGroupName string
}

type GroupEntry struct {
	DN   string
	Name string
}

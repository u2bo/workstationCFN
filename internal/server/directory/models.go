package directory

type Settings struct {
	Enabled              bool
	LoginLabel           string
	DefaultLoginMethod   string
	ServerURL            string
	StartTLSEnabled      bool
	TLSSkipVerify        bool
	BindDN               string
	BindPassword         string
	BindPasswordSet      bool
	UserBaseDN           string
	UserFilter           string
	UsernameAttribute    string
	DisplayNameAttribute string
	EmailAttribute       string
	GroupBaseDN          string
	GroupFilter          string
	GroupNameAttribute   string
	GroupMemberAttribute string
	DefaultRoleID        string
}

type RoleMapping struct {
	ID             string
	GroupMatchType string
	GroupValue     string
	RoleID         string
	Priority       int64
	Enabled        bool
}

package shared

import (
	"context"
	"net"
	"net/http"
	"strings"
)

const (
	AuditResultSuccess = "success"
	AuditResultFailure = "failure"
	AuditResultDenied  = "denied"

	AuditClientWebConsole     = "web_console"
	AuditClientAPIClient      = "api_client"
	AuditClientInstallWizard  = "install_wizard"
	AuditClientSystemSetup    = "system_setup"
	AuditClientUnknown        = "unknown"
	AuditClientWebConsoleName = "Web \u63a7\u5236\u53f0"
	AuditClientAPIClientName  = "API \u5ba2\u6237\u7aef"
	AuditClientUnknownName    = "\u672a\u77e5\u5ba2\u6237\u7aef"
)

type AuditActor struct {
	RequestID   string
	UserID      string
	Username    string
	DisplayName string
	RoleCode    string
	ClientType  string
	ClientName  string
	UserAgent   string
	IPAddress   string
}

type AuditEvent struct {
	Module        string
	Action        string
	ObjectType    string
	ObjectID      string
	ObjectName    string
	Result        string
	FailureReason string
	ChangeSummary map[string]any
	Metadata      map[string]any
}

type AuditRecorder interface {
	RecordAudit(ctx context.Context, actor AuditActor, event AuditEvent) error
}

type AuditActorContextKey struct{}

type AuditRequestOptions struct {
	TrustedProxyCIDRs []string
}

func ContextWithAuditActor(ctx context.Context, actor AuditActor) context.Context {
	return context.WithValue(ctx, AuditActorContextKey{}, actor)
}

func AuditActorFromContext(ctx context.Context) (AuditActor, bool) {
	if ctx == nil {
		return AuditActor{}, false
	}
	actor, ok := ctx.Value(AuditActorContextKey{}).(AuditActor)
	return actor, ok
}

func AuditActorFromContextOrRequest(ctx context.Context, r *http.Request, opts AuditRequestOptions) AuditActor {
	if actor, ok := AuditActorFromContext(ctx); ok {
		return actor
	}
	return AuditActorFromRequest(r, opts)
}

func AuditActorFromRequest(r *http.Request, opts AuditRequestOptions) AuditActor {
	if r == nil {
		clientType := AuditClientUnknown
		return AuditActor{ClientType: clientType, ClientName: AuditClientName(clientType)}
	}
	clientType := NormalizeAuditClientType(r.Header.Get("X-Workstation-Client"))
	return AuditActor{
		RequestID:  firstAuditHeader(r, "X-Request-ID", "X-Correlation-ID"),
		ClientType: clientType,
		ClientName: AuditClientName(clientType),
		UserAgent:  TruncateAuditString(r.UserAgent(), 512),
		IPAddress:  auditClientIP(r, opts),
	}
}

func NormalizeAuditClientType(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case AuditClientWebConsole:
		return AuditClientWebConsole
	case AuditClientAPIClient:
		return AuditClientAPIClient
	case AuditClientInstallWizard:
		return AuditClientInstallWizard
	case AuditClientSystemSetup:
		return AuditClientSystemSetup
	default:
		return AuditClientUnknown
	}
}

func AuditClientName(clientType string) string {
	switch clientType {
	case AuditClientWebConsole:
		return AuditClientWebConsoleName
	case AuditClientAPIClient:
		return AuditClientAPIClientName
	case AuditClientInstallWizard:
		return "\u5b89\u88c5\u5411\u5bfc"
	case AuditClientSystemSetup:
		return "\u7cfb\u7edf\u521d\u59cb\u5316"
	default:
		return AuditClientUnknownName
	}
}

func TruncateAuditString(value string, maxLength int) string {
	if maxLength <= 0 || len(value) <= maxLength {
		return value
	}
	return value[:maxLength]
}

func firstAuditHeader(r *http.Request, names ...string) string {
	for _, name := range names {
		if value := strings.TrimSpace(r.Header.Get(name)); value != "" {
			return value
		}
	}
	return ""
}

func auditClientIP(r *http.Request, opts AuditRequestOptions) string {
	remoteIP := remoteAddrHost(r.RemoteAddr)
	if remoteIP == "" {
		return ""
	}
	if !remoteMatchesTrustedProxy(remoteIP, opts.TrustedProxyCIDRs) {
		return remoteIP
	}
	if forwarded := firstForwardedIP(r.Header.Get("X-Forwarded-For")); forwarded != "" {
		return forwarded
	}
	if realIP := strings.TrimSpace(r.Header.Get("X-Real-IP")); realIP != "" {
		if parsed := net.ParseIP(realIP); parsed != nil {
			return parsed.String()
		}
	}
	return remoteIP
}

func remoteAddrHost(remoteAddr string) string {
	remoteAddr = strings.TrimSpace(remoteAddr)
	if remoteAddr == "" {
		return ""
	}
	if host, _, err := net.SplitHostPort(remoteAddr); err == nil {
		if ip := net.ParseIP(host); ip != nil {
			return ip.String()
		}
		return host
	}
	if ip := net.ParseIP(remoteAddr); ip != nil {
		return ip.String()
	}
	return remoteAddr
}

func remoteMatchesTrustedProxy(remoteIP string, cidrs []string) bool {
	if len(cidrs) == 0 {
		return false
	}
	ip := net.ParseIP(remoteIP)
	if ip == nil {
		return false
	}
	for _, rawCIDR := range cidrs {
		_, network, err := net.ParseCIDR(strings.TrimSpace(rawCIDR))
		if err != nil {
			continue
		}
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

func firstForwardedIP(header string) string {
	for _, part := range strings.Split(header, ",") {
		candidate := strings.TrimSpace(part)
		if candidate == "" {
			continue
		}
		if ip := net.ParseIP(candidate); ip != nil {
			return ip.String()
		}
	}
	return ""
}

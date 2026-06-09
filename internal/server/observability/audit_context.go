package observability

import (
	"context"
	"net"
	"net/http"
	"strings"
)

type AuditContextOptions struct {
	TrustedProxyCIDRs []string
}

type auditActorContextKey struct{}

func ContextWithAuditActor(ctx context.Context, actor AuditActorContext) context.Context {
	return context.WithValue(ctx, auditActorContextKey{}, actor)
}

func AuditActorFromContext(ctx context.Context) (AuditActorContext, bool) {
	if ctx == nil {
		return AuditActorContext{}, false
	}
	actor, ok := ctx.Value(auditActorContextKey{}).(AuditActorContext)
	return actor, ok
}

func AuditContextFromRequest(r *http.Request, opts AuditContextOptions) AuditActorContext {
	if r == nil {
		return AuditActorContext{ClientType: AuditClientUnknown, ClientName: AuditClientName(AuditClientUnknown)}
	}
	clientType := NormalizeAuditClientType(r.Header.Get("X-Workstation-Client"))
	actor := AuditActorContext{
		RequestID:  firstHeader(r, "X-Request-ID", "X-Correlation-ID"),
		ClientType: clientType,
		ClientName: AuditClientName(clientType),
		UserAgent:  TruncateAuditUserAgent(r.UserAgent()),
		IPAddress:  auditClientIP(r, opts),
	}
	return actor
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
		return "Web 控制台"
	case AuditClientAPIClient:
		return "API 客户端"
	case AuditClientInstallWizard:
		return "安装向导"
	case AuditClientSystemSetup:
		return "系统初始化"
	default:
		return "未知客户端"
	}
}

func firstHeader(r *http.Request, names ...string) string {
	for _, name := range names {
		if value := strings.TrimSpace(r.Header.Get(name)); value != "" {
			return value
		}
	}
	return ""
}

func auditClientIP(r *http.Request, opts AuditContextOptions) string {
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

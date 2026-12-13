package web

import (
	"context"
	"crypto/rand"
	"log/slog"
	"net/http"
	"net/netip"
)

type contextKey int

const (
	requestInfoKey contextKey = iota
	staffKey
)

// requestInfo identifies a request and its visitor.
type requestInfo struct {
	ID string
	IP netip.Addr
}

// withRequestInfo gives each request an ID, also sent back in X-Request-ID so
// a visitor can quote it, and works out the visitor's address.
func withRequestInfo(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		info := requestInfo{ID: rand.Text()[:12], IP: clientIP(r)}
		w.Header().Set("X-Request-ID", info.ID)

		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestInfoKey, info)))
	})
}

func infoFrom(ctx context.Context) requestInfo {
	info, _ := ctx.Value(requestInfoKey).(requestInfo)
	return info
}

// clientIP trusts the CF-Connecting-IP header only from a proxy on this
// machine, which is Caddy passing on what Cloudflare set. From anywhere else
// the header could say anything, so the connection's own address is used.
func clientIP(r *http.Request) netip.Addr {
	remote, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return netip.Addr{}
	}

	addr := remote.Addr().Unmap()

	if addr.IsLoopback() {
		if forwarded, err := netip.ParseAddr(r.Header.Get("CF-Connecting-IP")); err == nil {
			return forwarded.Unmap()
		}
	}

	return addr
}

// LogHandler adds the current request's ID to every record logged with its
// context, so all the lines about one request can be found together.
func LogHandler(h slog.Handler) slog.Handler {
	return logHandler{h}
}

type logHandler struct {
	slog.Handler
}

func (h logHandler) Handle(ctx context.Context, record slog.Record) error {
	if info := infoFrom(ctx); info.ID != "" {
		record.AddAttrs(slog.String("request_id", info.ID))
	}

	return h.Handler.Handle(ctx, record)
}

func (h logHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return logHandler{h.Handler.WithAttrs(attrs)}
}

func (h logHandler) WithGroup(name string) slog.Handler {
	return logHandler{h.Handler.WithGroup(name)}
}

package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync/atomic"
	"time"

	"github.com/a1sarpi/gloadbal/proxy/health"
)

// Proxy простой кастомный http-прокси
type Proxy struct {
	health *health.ProxyHealth
	proxy  *httputil.ReverseProxy
	load   atomic.Int32
}

// NewProxy конструктор для Proxy
func NewProxy(addr *url.URL) *Proxy {
	return &Proxy{
		proxy:  httputil.NewSingleHostReverseProxy(addr),
		health: health.NewProxyHealth(addr),
	}
}

// ServeHTTP проксирует входящие запросы
func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.load.Add(1)
	defer p.load.Add(-1)
	p.proxy.ServeHTTP(w, r)
}

// IsAvailable возвращает значение, показывающее
// успешно ли было произведено соединение
func (p *Proxy) IsAvailable() bool {
	return p.health.IsAvailable()
}

// SetHealth
func (p *Proxy) SetHealthCheck(check func(addr *url.URL) bool, period time.Duration) {
	p.health.SetHealthCheck(check, period)
}

// GetLoad возвращает число запросов обслуживаемых
// проксей в текущий момент
func (p *Proxy) GetLoad() int32 {
	return p.load.Load()
}

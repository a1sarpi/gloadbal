package iterator

import (
	"sync/atomic"

	"github.com/a1sarpi/gloadbal/proxy"
)

// RoundRobin самый прямой итератор, который
// последовательно и циклично перенаправляет запросы
type RoundRobin struct {
	proxies commonProxiesBunch
	current atomic.Int32
}

func NewRoundRobin(proxies ...*proxy.Proxy) Iterator {
	bunch := make(commonProxiesBunch, 0, len(proxies))
	for _, p := range proxies {
		bunch = append(bunch, p)
	}

	rr := &RoundRobin{
		proxies: bunch,
	}

	rr.current.Store(-1)
	return rr
}

// Next возвращает следующий доступный прокси
func (r *RoundRobin) Next() (*proxy.Proxy, error) {
	next := r.current.Add(1) % int32(r.proxies.Len())
	r.current.Store(next)
	return getAvailableProxy(r.proxies, int(next))
}

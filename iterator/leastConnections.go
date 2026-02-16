package iterator

import (
	"fmt"
	"sort"

	"github.com/a1sarpi/gloadbal/proxy"
)

// LeastConnections итератор, возвращающий следующий
// наименее загруженный прокси
type LeastConnections struct {
	proxies commonProxiesBunch
}

// NewLeastConnections конструктор
// LeastConnection-итератора
func NewLeastConnections(proxies ...*proxy.Proxy) Iterator {
	bunch := make(commonProxiesBunch, 0, len(proxies))
	for _, p := range proxies {
		bunch = append(bunch, p)
	}

	return &LeastConnections{
		proxies: bunch,
	}
}

// Next возвращает следующий наименее
// загруженный доступный прокси
func (r *LeastConnections) Next() (*proxy.Proxy, error) {
	if r.proxies.Len() != 0 {
		proxies := append(r.proxies[:0:0], r.proxies...)
		sort.SliceStable(proxies, func(i, j int) bool {
			return proxies[i].GetLoad() < proxies[j].GetLoad()
		})
		return getAvailableProxy(proxies, 0)
	}

	return nil, fmt.Errorf("no proxies set")
}

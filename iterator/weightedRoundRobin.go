package iterator

import (
	"sync"

	"github.com/a1sarpi/gloadbal/proxy"
)

// WeightedRoundRobin тот же RoundRobin, но с весами
type WeightedRoundRobin struct {
	proxies weightedProxiesBunch

	mu       sync.Mutex
	current  int32
	reqCount int32
}

// NewWeightedRoundRobin принимает мапу прокси с весами
// и возвращает итератор, переключающийся между прокси,
// в зависимости от ее веса
func NewWeightedRoundRobin(proxies map[*proxy.Proxy]int32) Iterator {
	bunch := make(weightedProxiesBunch, 0, len(proxies))
	for p, w := range proxies {
		bunch = append(bunch, &proxyWithWeight{
			Proxy:  p,
			weight: w,
		})
	}

	return &WeightedRoundRobin{
		proxies: bunch,
	}
}

// Next возвращает следующую прокси в зависимости
// от ее нагрузки (веса)
func (w *WeightedRoundRobin) Next() (*proxy.Proxy, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	currentProxy := w.proxies[w.current]
	if w.reqCount < currentProxy.weight {
		w.reqCount++
	} else {
		w.current = (w.current + 1) % int32(w.proxies.Len())
		w.reqCount = 1
	}

	return getAvailableProxy(w.proxies, int(w.current))
}

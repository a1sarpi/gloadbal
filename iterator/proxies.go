package iterator

import (
	"fmt"

	"github.com/a1sarpi/gloadbal/proxy"
)

type proxiesBunch interface {
	Len() int
	Get(idx int) *proxy.Proxy
}

// getAvailableProxy проходится по всем прокси и
// возвращает первые доступный, начиная с указанного индекса
// если нет доступных, то возвращает ошибку
func getAvailableProxy(proxies proxiesBunch, marker int) (*proxy.Proxy, error) {
	for i := 0; i < proxies.Len(); i++ {
		tryProxy := (marker + i) % proxies.Len()
		p := proxies.Get(tryProxy)

		if p.IsAvailable() {
			return p, nil
		}
	}

	return nil, fmt.Errorf("all proxies are unavailable")
}

// commonProxiesBunch простейшая имплементация прокси
type commonProxiesBunch []*proxy.Proxy

func (b commonProxiesBunch) Len() int { return len(b) }

func (b commonProxiesBunch) Get(idx int) *proxy.Proxy { return b[idx] }

// weightedProxiesBunch имплементация прокси с весом
type weightedProxiesBunch []*proxyWithWeight

func (b weightedProxiesBunch) Len() int { return len(b) }

func (b weightedProxiesBunch) Get(idx int) *proxy.Proxy { return b[idx].Proxy }

// proxyWithWeight обертка над прокси с добавлением веса
type proxyWithWeight struct {
	*proxy.Proxy
	weight int32
}

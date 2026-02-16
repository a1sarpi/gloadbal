package proxy

import (
	"fmt"

	"github.com/a1sarpi/gloadbal/proxy"
)

type proxiesBunch interface {
	Len() int
	Get(idx int) *proxy.Proxy
}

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

type commonProxiesBunch []*proxy.Proxy

func (b commonProxiesBunch) Len() int { return len(b) }

func (b commonProxiesBunch) Get(idx int) *proxy.Proxy { return b[idx] }

type weightedProxiesBunch []*proxyWithWeight

func (b weightedProxiesBunch) Len() int { return len(b) }

func (b weightedProxiesBunch) Get(idx int) *proxy.Proxy { return b[idx].Proxy }

type proxyWithWeight struct {
	*proxy.Proxy
	weight int32
}

package iterator

import (
	"fmt"
	"math/rand"

	"github.com/a1sarpi/gloadbal/proxy"
)

// Random выбирает случайный прокси из доступных
type Random struct {
	proxies commonProxiesBunch
}

// NewRandom получает прокси и seed-функцию для
// инициализации случайного индекса. Возвращает итератор
func NewRandom(seed func(), proxies ...*proxy.Proxy) Iterator {
	bunch := make(commonProxiesBunch, 0, len(proxies))
	for _, p := range proxies {
		bunch = append(bunch, p)
	}
	seed()
	return &Random{
		proxies: bunch,
	}
}

// Next возвращает случайный следующий доступный прокси
func (r *Random) Next() (*proxy.Proxy, error) {
	if r.proxies.Len() > 0 {
		n := rand.Intn(r.proxies.Len())
		return getAvailableProxy(r.proxies, n)
	}

	return nil, fmt.Errorf("no proxies set")
}

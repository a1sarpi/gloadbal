package iterator

import "github.com/a1sarpi/gloadbal/proxy"

type Iterator interface {
	Next() (*proxy.Proxy, error)
}

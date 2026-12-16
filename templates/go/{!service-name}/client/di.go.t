package client

import (
⏩	▶client_name◀ "▶Service➡Module≔◀/client/▶client-name◀"⏪
)

type Config struct {
⏩	▶ClientName◀ string⏪
}

type Clients struct {
⏩	▶ClientName◀ *▶client_name◀.Client⏪
}

func New(c Config) *Clients {
	return &Clients{
		// maker:keep-di-clients
⏩		▶ClientName◀: ▶client_name◀.New(c.▶ClientName◀),⏪
	}
}

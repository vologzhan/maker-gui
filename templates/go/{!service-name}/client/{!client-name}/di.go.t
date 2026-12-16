package ▶client_name◀

import (
	"time"
	"▶Service➡Module≔◀/util/http"
)

▶// maker:source=▶⬇Client➡Source≔◀◀
type Client struct {
	http *http.Client
}

func New(url string) *Client {
	return &Client{http.NewClient(url, http.Timeout(▶⬇Client➡TimeoutMs≔10000◀*time.Millisecond), http.Retries(▶⬇Client➡Retries≔0◀))}
}

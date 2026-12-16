package ▶client_name◀

import (
	"context"
	"time"
	"▶Service➡Module≔◀/util/http"
)

⏩▶// maker:endpoint=▶⬇Endpoint➡Source≔◀◀
func (c *Client) ▶⬇EndpointName◀(ctx context.Context, req ▶⬇Endpoint➡Request≔http.Empty◀) (*▶⬇Endpoint➡Response≔http.Empty◀, error) {
	return http.Call[▶Endpoint➡Response◀](ctx, c.http, http.Method▶⬇Endpoint➡Method◀, "▶⬇Endpoint➡Path≔◀", req▶, http.Timeout(▶⬇Endpoint➡TimeoutMs◀*time.Millisecond)◀▶, http.Retries(▶⬇Endpoint➡Retries◀)◀)
}
⏪

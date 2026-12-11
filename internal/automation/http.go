package automation

import (
	"context"
	"time"

	"github.com/xanygo/anygo/xhttp/xhttpc"
	"github.com/xanygo/anygo/xlog"
	"github.com/xanygo/anygo/xnet/xservice"
)

type HTTP struct {
	ua      string
	timeout time.Duration
}

func (hc *HTTP) SetUserAgent(ua string) {
	hc.ua = ua
}

func (hc *HTTP) UserAgent() string {
	return hc.ua
}

func (hc *HTTP) SetTimeout(timeout time.Duration) {
	hc.timeout = timeout
}

func (hc *HTTP) Timeout() time.Duration {
	if hc.timeout > 0 {
		return hc.timeout
	}
	return 30 * time.Second
}

func (hc *HTTP) Get(url string) HTTPResult {
	ctx, cancel := context.WithTimeout(context.Background(), hc.Timeout())
	defer cancel()
	sr := &xhttpc.StoredResponse{}
	err := xhttpc.Get(ctx, xservice.Dummy, url, xhttpc.TeeReader(sr))
	if err != nil {
		xlog.Warn(ctx, "HTTP.Get", xlog.String("url", url), xlog.Err("error", err))
	} else {
		xlog.Info(ctx, "HTTP.Get", xlog.String("url", url), xlog.Int("statusCode", sr.StatusCode))
	}
	return HTTPResult{
		err:        err,
		sr:         sr,
		StatusCode: sr.StatusCode,
	}
}

type HTTPResult struct {
	err        error
	sr         *xhttpc.StoredResponse
	StatusCode int
}

func (hr HTTPResult) OK() bool {
	return hr.err == nil
}

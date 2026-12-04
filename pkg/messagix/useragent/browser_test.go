package useragent

import "testing"

func TestFromUserAgent(t *testing.T) {
	mac := "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/142.0.0.0 Safari/537.36"
	b := FromUserAgent(mac)
	if b.UserAgent != mac || b.OSName != "macOS" || b.SecCHPlatform != `"macOS"` {
		t.Errorf("mac: %+v", b)
	}
	if want := `"Not-A.Brand";v="99", "Google Chrome";v="142", "Chromium";v="142"`; b.SecCHUserAgent != want {
		t.Errorf("sec-ch-ua = %s", b.SecCHUserAgent)
	}
	if want := `"Not-A.Brand";v="99.0.0.0", "Google Chrome";v="142.0.0.0", "Chromium";v="142.0.0.0"`; b.SecCHFullVersionList != want {
		t.Errorf("full version list = %s", b.SecCHFullVersionList)
	}
	win := FromUserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/142.0.0.0 Safari/537.36")
	if win.OSName != "Windows" {
		t.Errorf("windows: %+v", win)
	}
	if got := FromUserAgent(""); got != Default {
		t.Errorf("empty: %+v", got)
	}
	if got := FromUserAgent("Mozilla/5.0 (Macintosh) Safari/605.1.15"); got != Default {
		t.Errorf("not chrome: %+v", got)
	}
}

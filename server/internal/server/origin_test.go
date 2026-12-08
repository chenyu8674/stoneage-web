package server

import (
	"net/http"
	"testing"
)

func TestWSOriginPatterns(t *testing.T) {
	req := func(origin, host, site string) *http.Request {
		r, err := http.NewRequest(http.MethodGet, "http://"+host+"/ws", nil)
		if err != nil {
			t.Fatal(err)
		}
		r.Host = host
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		if site != "" {
			r.Header.Set("Sec-Fetch-Site", site)
		}
		return r
	}
	if got := wsOriginPatterns(req("http://127.0.0.1:8800", "127.0.0.1:8800", ""), nil); len(got) != 0 {
		t.Fatalf("同源不需要额外名单：%v", got)
	}
	got := wsOriginPatterns(req("https://play.example", "internal:8800", "same-origin"), nil)
	if len(got) != 1 || got[0] != "play.example" {
		t.Fatalf("反代后的同源页面应放行玩家打开的地址，得到 %v", got)
	}
	if got := wsOriginPatterns(req("https://evil.example", "internal:8800", "cross-site"), nil); len(got) != 0 {
		t.Fatalf("别的网站不能连：%v", got)
	}
	got = wsOriginPatterns(req("https://play.example", "internal:8800", "cross-site"), []string{"play.example"})
	if len(got) != 1 || got[0] != "play.example" {
		t.Fatalf("设定档里的来源应保留：%v", got)
	}
}

package filter

import (
	"testing"

	"tvbox-aggregator/internal/model"
)

func TestIsAdultText(t *testing.T) {
	adult := []string{
		"🔞午夜剧场",
		"麻豆传媒",
		"成人动漫",
		"国产自拍",
		"探花视频",
		"无码流出",
		"里番",
		"禁漫天堂",
		"草榴社区",
		"糖心Vlog",
		"4k-av",
		"AV女优",
		"国产AV",
		"av片",
		"AV99",
		"91porn",
		"91av",
		"onlyfans",
		"Pornhub",
		"xVideos",
		"sex8",
		"hotsex",
		"18+禁",
		"18+视频",
		"R18",
		"r-18",
		"javbus",
		"JAVHD",
		"JAV",
		"色情",
		"情色",
		"福利姬",
		"人妻",
		"少妇",
		"嫩模",
		"三级片",
		"伦理片",
		"性爱",
		"裸聊",
		"偷拍",
		"约炮",
		"楼凤",
		"黑料不打烊",
		"🔞",
		"a片",
		"h动漫",
		"PPT色情",
	}
	for _, s := range adult {
		if !IsAdultText(s) {
			t.Errorf("应识别为成人内容: %q", s)
		}
	}

	safe := []string{
		"",
		"🎬热播┃影视",
		"🌸樱花动漫",
		"🐾日本┃动漫",
		"🌞光影┃不卡",
		"🔥┃骚火┃影视",
		"🅱️┃TVB┃云播",
		"⛱┃可可┃采集",
		"🌾┃农民┃直连",
		"👁️WebDav┃DIY👁️",
		"csp_WebDAVGuard",
		"2018+年度合集",
		"三级医院",
		"特色片源",
		"特色站点",
		"Watch漫画",
		"OVA片源",
		"色戒",
		"avalanche",
		"avatar",
		"java",
		"nav",
		"favorite",
		"bravo",
		"classic",
		"par18",
		"essex",
		"unisex",
	}
	for _, s := range safe {
		if IsAdultText(s) {
			t.Errorf("不应误判为成人内容: %q", s)
		}
	}
}

func TestIsAdultURL(t *testing.T) {
	adult := []string{
		"https://www.pornhub.com/view_video.php",
		"http://sex8.cc/api.php/provide/vod",
		"https://91av.net/",
		"http://av99.example.com/api",
		"https://example.com/4k-av/list",
		"https://example.com/%E8%89%B2%E6%83%85/1",
		"https://cyuan.netlify.app/tvbox/lives/18+/18+2023.txt",
		"https://example.com/onlyfans/user",
		"https://javdb.com/v/abc",
		"https://www.onlyfans.com/user",
		"https://naixxzy.com/api.php/provide/vod/",
		"https://jkunzyapi.com/api.php/provide/vod/",
	}
	for _, u := range adult {
		if !IsAdultURL(u) {
			t.Errorf("应识别为成人 URL: %q", u)
		}
	}

	safe := []string{
		"",
		"https://avatars.githubusercontent.com/u/123",
		"https://example.com/java/script.js",
		"https://example.com/nav/favicon.ico",
		"https://example.com/avocado/recipe",
		"https://example.com/avalon",
		"http://raw.liucn.cc/box/m.json",
		"https://www.6vdy.org/",
		"https://alist.example.com/config.json",
		"https://api.github.com/repos/x/y",
	}
	for _, u := range safe {
		if IsAdultURL(u) {
			t.Errorf("不应误判为成人 URL: %q", u)
		}
	}
}

func TestIsAdultSite(t *testing.T) {
	cases := []struct {
		name string
		site model.Site
		want bool
	}{
		{"正常影视", model.Site{Name: "🎬热播┃影视", API: "https://example.com/api.php/provide/vod"}, false},
		{"名称成人", model.Site{Name: "🔞午夜剧场", API: "https://example.com/api"}, true},
		{"key 成人", model.Site{Name: "资源站", Key: "4k-av", API: "csp_Normal"}, true},
		{"api 成人域名", model.Site{Name: "正常影视", API: "http://sex8.cc/api.php/provide/vod"}, true},
		{"ext 含成人词", model.Site{Name: "正常影视", Ext: `{"url":"https://example.com/porn/1"}`, Type: model.IntPtr(3)}, true},
		{"jar 成人域名", model.Site{Name: "正常影视", Jar: "https://javbus.com/a.jar", Type: model.IntPtr(3)}, true},
		{"分类成人", model.Site{Name: "正常影视", Categories: []string{"伦理片"}}, true},
		{"webdav 正常", model.Site{Name: "网盘", API: "csp_WebDAVGuard"}, false},
	}
	for _, c := range cases {
		if got := IsAdultSite(c.site); got != c.want {
			t.Errorf("%s: IsAdultSite=%v，期望 %v (%+v)", c.name, got, c.want, c.site)
		}
	}
}

func TestIsAdultSource(t *testing.T) {
	cases := []struct {
		name string
		src  model.SourceConfig
		want bool
	}{
		{"正常采集站", model.SourceConfig{Name: "正常影视", URL: "https://example.com/api.php/provide/vod", Type: "collect"}, false},
		{"名称命中", model.SourceConfig{Name: "麻豆传媒", URL: "https://example.com/api"}, true},
		{"URL 命中", model.SourceConfig{Name: "订阅", URL: "https://example.com/porn/sub.json", Type: "subscription"}, true},
		{"API 命中", model.SourceConfig{Name: "站点", API: "https://example.com/91porn/api"}, true},
		{"key 命中", model.SourceConfig{Name: "站点", Key: "4k-av"}, true},
		{"ext 命中", model.SourceConfig{Name: "站点", Ext: "https://example.com/onlyfans"}, true},
		{"分类命中", model.SourceConfig{Name: "站点", Categories: []string{"成人动漫"}}, true},
		{"请求头命中", model.SourceConfig{Name: "站点", Headers: map[string]string{"Referer": "https://pornhub.com/"}}, true},
	}
	for _, c := range cases {
		if got := IsAdultSource(c.src); got != c.want {
			t.Errorf("%s: IsAdultSource=%v，期望 %v (%+v)", c.name, got, c.want, c.src)
		}
	}
}

func TestIsAdultWhitelist(t *testing.T) {
	if IsAdultWhitelist(model.WhitelistEntry{Name: "保底-360采集", URL: "https://360zy.com/api.php/provide/vod"}) {
		t.Error("正常白名单不应被误判")
	}
	if !IsAdultWhitelist(model.WhitelistEntry{Name: "🔞福利影视", URL: "https://example.com/api"}) {
		t.Error("成人白名单应被识别")
	}
	if !IsAdultWhitelist(model.WhitelistEntry{Name: "正常名称", URL: "https://example.com/api", Note: "色情"}) {
		t.Error("备注含成人关键词应被识别")
	}
}

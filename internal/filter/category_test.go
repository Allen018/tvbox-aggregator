package filter

import (
	"testing"

	"tvbox-aggregator/internal/model"
)

func TestIsNonVodText(t *testing.T) {
	excluded := []string{
		"呦呦 • DJ",
		"世界 • 听书",
		"堇夏 • 听书",
		"养生 • 知识",
		"童趣 • 儿童",
		"兔小贝 • 儿童",
		"👼宝宝┃儿歌",
		"📚儿童┃启蒙",
		"🅱️少儿",
		"🎧有声┃小说",
		"🎵音乐┃MV",
		"🎼KTV┃音乐",
		"蜻蜓 • FM",
		"蜻蜓FM",
		"🎬广场舞教学",
		"📺央视｜少儿",
	}
	for _, s := range excluded {
		if !IsNonVodText(s) {
			t.Errorf("应识别为非影视点播类别: %q", s)
		}
	}

	safe := []string{
		"",
		"🎬热播┃影视",
		"🐾日本┃动漫",
		"📺综艺┃热播",
		"🌞光影┃不卡",
		"⏮️┃低端┃外剧",
		"✌比特",
		"csp_Djuu",
		"csp_QingtingFM",
		"adjust",
	}
	for _, s := range safe {
		if IsNonVodText(s) {
			t.Errorf("不应误判为非影视点播类别: %q", s)
		}
	}
}

func TestIsNonVodSiteAndSource(t *testing.T) {
	if !IsNonVodSite(model.Site{Name: "正常名称", Key: "normal", Categories: []string{"听书"}}) {
		t.Error("站点分类含听书应被识别")
	}
	if !IsNonVodSite(model.Site{Name: "呦呦 • DJ", API: "csp_Djuu"}) {
		t.Error("站点名称含 DJ 应被识别")
	}
	if IsNonVodSite(model.Site{Name: "🎬热播┃影视", Key: "hot", API: "https://example.com/dj/api"}) {
		t.Error("API 路径含 dj 不应导致正常影视站被误判")
	}
	if !IsNonVodSource(model.SourceConfig{Name: "世界 • 听书", URL: "https://example.com/sub.json"}) {
		t.Error("源名称含听书应被识别")
	}
	if IsNonVodSource(model.SourceConfig{Name: "老刘备", URL: "http://raw.liucn.cc/box/m.json"}) {
		t.Error("正常订阅源不应被误判")
	}
}

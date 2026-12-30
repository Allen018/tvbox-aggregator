package builder

import (
	"fmt"
	"testing"

	"tvbox-aggregator/internal/model"
)

func TestRewriteJar(t *testing.T) {
	b := New("https://cdn.example.com/jar", "dist")
	s := model.Site{
		Name: "爬虫站",
		Type: model.IntPtr(3),
		Jar:  "https://upstream.example.com/spider/abc.jar;md5;deadbeef",
	}
	got := b.rewriteJar(s)
	if got.Jar != "https://cdn.example.com/jar/abc.jar" {
		t.Errorf("jar 重写错误: %q", got.Jar)
	}

	// 无基础地址时不重写
	b2 := New("", "dist")
	got2 := b2.rewriteJar(s)
	if got2.Jar != s.Jar {
		t.Error("无 JarBaseURL 时不应重写")
	}
}

func TestBuildSubscriptionCleaning(t *testing.T) {
	b := New("", "dist")
	probes := map[string]*model.WhitelistProbe{
		"http://wl-alive.com/api": {Alive: true},
		"http://wl-dead.com/api":  {Alive: false},
	}
	sites := []model.Site{
		{Name: "白名单影视", SourceURL: "http://wl-alive.com/api", Status: model.StatusOK, Tags: []string{"[国内直连]"}},
		{Name: "白名单失效", SourceURL: "http://wl-dead.com/api", Status: model.StatusOK, Tags: []string{"[国内直连]"}},
		{Name: "测速剧圈", SourceURL: "http://ok.com/api", Status: model.StatusOK, Score: 5.0},
		{Name: "含广告影视", SourceURL: "http://ad.com/api", Status: model.StatusAd, Score: 9.0},
		{Name: "失效剧集", SourceURL: "http://fail.com/api", Status: model.StatusFailed, Score: 0},
		{Name: "爬虫动漫", SourceURL: "http://spider.com/", Type: model.IntPtr(1), IsSpider: true},
	}
	cfg := b.buildSubscription(sites, probes, 15)
	if len(cfg.Sites) != 3 {
		t.Fatalf("期望 3 个站点（白名单存活 + 测速成功 + 爬虫），实际 %d: %+v", len(cfg.Sites), cfg.Sites)
	}
	// 排序：白名单置顶 → 测速成功 → 爬虫站保底
	if cfg.Sites[0].Name != "白名单影视" {
		t.Errorf("首位应为白名单源，实际 %q", cfg.Sites[0].Name)
	}
	if cfg.Sites[1].Name != "测速剧圈" {
		t.Errorf("次位应为测速成功源，实际 %q", cfg.Sites[1].Name)
	}
	if cfg.Sites[2].Name != "爬虫动漫" {
		t.Errorf("末位应为爬虫站，实际 %q", cfg.Sites[2].Name)
	}
}

func TestBuildSubscriptionSpiderFillsRemaining(t *testing.T) {
	b := New("", "dist")
	var ranked []model.Site
	for i := 0; i < 3; i++ {
		ranked = append(ranked, model.Site{
			Name:      fmt.Sprintf("影视源%d", i),
			SourceURL: fmt.Sprintf("http://r%d.com/api", i),
			Status:    model.StatusOK,
			Score:     float64(3 - i),
		})
	}
	sites := append(ranked, model.Site{
		Name: "剧集爬虫", SourceURL: "http://spider.com/", Type: model.IntPtr(1), IsSpider: true,
	})
	// topN=5：3 个实测源全部保留，爬虫站只填剩余名额
	cfg := b.buildSubscription(sites, nil, 5)
	if len(cfg.Sites) != 4 {
		t.Fatalf("期望 4 个，实际 %d", len(cfg.Sites))
	}
	if cfg.Sites[3].Name != "剧集爬虫" {
		t.Errorf("爬虫站应排在实测源之后，实际 %q", cfg.Sites[3].Name)
	}
	if cfg.Sites[0].Score != 3 || cfg.Sites[2].Score != 1 {
		t.Errorf("实测源应按评分降序排列: %+v", cfg.Sites)
	}
}

func TestBuildSubscriptionSpiderDiverseSort(t *testing.T) {
	b := New("", "dist")
	var ranked []model.Site
	for i := 0; i < 5; i++ {
		ranked = append(ranked, model.Site{
			Name:      fmt.Sprintf("影视源%d", i),
			SourceURL: fmt.Sprintf("http://r%d.com/api", i),
			Status:    model.StatusOK,
			Score:     float64(5 - i),
		})
	}
	// 爬虫站：快订阅(2个站点，故意乱序输入验证组内排序)、慢订阅(1个)、未探测、失败
	sites := append(ranked,
		model.Site{Name: "快B剧", SourceURL: "http://sub2.com/", Type: model.IntPtr(1), IsSpider: true, Status: model.StatusOK, LatencyMs: 120},
		model.Site{Name: "快A剧", SourceURL: "http://sub2.com/", Type: model.IntPtr(1), IsSpider: true, Status: model.StatusOK, LatencyMs: 120},
		model.Site{Name: "慢影", SourceURL: "http://sub1.com/", Type: model.IntPtr(1), IsSpider: true, Status: model.StatusOK, LatencyMs: 800},
		model.Site{Name: "未探测影视", SourceURL: "http://sub3.com/", Type: model.IntPtr(1), IsSpider: true},
		model.Site{Name: "失败剧集", SourceURL: "http://sub4.com/", Type: model.IntPtr(1), IsSpider: true, Status: model.StatusFailed, LatencyMs: 50},
	)
	cfg := b.buildSubscription(sites, nil, 15)
	if len(cfg.Sites) != 10 {
		t.Fatalf("期望 10 个站点，实际 %d", len(cfg.Sites))
	}
	// 爬虫段：快订阅与慢订阅轮询交错（快A剧, 慢影, 快B剧），未探测/失败排最后
	want := []string{"快A剧", "慢影", "快B剧", "未探测影视", "失败剧集"}
	for i, w := range want {
		if cfg.Sites[5+i].Name != w {
			t.Errorf("第 %d 个爬虫站=%q，期望 %q（完整: %+v）", i, cfg.Sites[5+i].Name, w, cfg.Sites[5:])
		}
	}
}

func TestBuildSubscriptionCategoryExclusion(t *testing.T) {
	b := New("", "dist")
	sites := []model.Site{
		{Name: "⚽八八┃看球", Type: model.IntPtr(1), Status: model.StatusOK, SourceURL: "http://s1.com/"},                                                                     // 体育 → 排除
		{Name: "📚初中┃课堂", Type: model.IntPtr(1), Status: model.StatusOK, SourceURL: "http://s2.com/"},                                                                     // 教育 → 排除
		{Name: "🎬热播┃影视", Type: model.IntPtr(1), Status: model.StatusOK, SourceURL: "http://s3.com/"},                                                                     // 影视 → 保留
		{Name: "🧲新6V┃磁力", Type: model.IntPtr(1), Status: model.StatusOK, SourceURL: "http://s4.com/"},                                                                    // 磁力 → 排除
		{Name: "🐻剧圈┃影视", Type: model.IntPtr(1), Status: model.StatusOK, SourceURL: "http://s5.com/"},                                                                     // 影视 → 保留
		{Name: "🐾日本┃动漫", Type: model.IntPtr(1), Status: model.StatusOK, SourceURL: "http://s6.com/"},                                                                     // 动漫 → 保留
		{Name: "🎵音乐┃MV", Type: model.IntPtr(1), Status: model.StatusOK, SourceURL: "http://s7.com/"},                                                                     // 音乐 → 排除
		{Name: "📺综艺┃热播", Type: model.IntPtr(1), Status: model.StatusOK, SourceURL: "http://s8.com/"},                                                                     // 综艺 → 保留
		{Name: "🌞光影┃不卡", Type: model.IntPtr(1), Status: model.StatusOK, SourceURL: "http://s9.com/"},                                                                     // 通用影视 → 保留
		{Name: "📺哔哩哔哩", Type: model.IntPtr(1), Status: model.StatusOK, SourceURL: "http://s10.com/"},                                                                     // 哔哩 → 排除
		{Name: "推送中心", Type: model.IntPtr(1), Status: model.StatusOK, SourceURL: "http://s11.com/"},                                                                      // 推送 → 排除
		{Name: "宜搜搜索", Type: model.IntPtr(1), Status: model.StatusOK, SourceURL: "http://s12.com/"},                                                                      // 搜索 → 排除
		{Name: "玩偶哥哥｜4K弹幕", API: "csp_WoGGuard", Type: model.IntPtr(3), Status: model.StatusOK, SourceURL: "http://s13.com/"},                                            // 网盘系列 → 排除
		{Name: "弹幕｜玩偶[jar]", API: "csp_Wogg", Type: model.IntPtr(3), Status: model.StatusOK, SourceURL: "http://s14.com/"},                                               // 网盘系列 → 排除
		{Name: "聚剧剧｜四盘", API: "csp_Seedhub", Type: model.IntPtr(3), Status: model.StatusOK, SourceURL: "http://s15.com/"},                                                // 泛“盘” → 排除
		{Name: "普通影视", API: "csp_Alist", Ext: "http://alist.example.com/config.json", Type: model.IntPtr(3), Status: model.StatusOK, SourceURL: "http://s16.com/"},       // ext 网盘 → 排除
		{Name: "應用商店", API: "csp_Market", Type: model.IntPtr(3), Status: model.StatusOK, SourceURL: "http://s17.com/"},                                                   // 非点播工具 → 排除
		{Name: "科普 | 急救[jar]", API: "csp_FirstAid", Type: model.IntPtr(3), Status: model.StatusOK, SourceURL: "http://s18.com/"},                                         // 非点播工具 → 排除
		{Name: "配置 | 中心[jar]", API: "csp_Config", Ext: "http://x/token.json", Type: model.IntPtr(3), Status: model.StatusOK, SourceURL: "http://s19.com/"},               // 非点播工具 → 排除
		{Name: "📺︎┃电视┃点播", Key: "直播转点播", API: "http://x/zb.min.js", Type: model.IntPtr(3), Status: model.StatusOK, SourceURL: "http://s20.com/"},                         // key 含“直播” → 排除
		{Name: "💋┃搭讪┃教程", API: "csp_Bili", Type: model.IntPtr(3), Status: model.StatusOK, SourceURL: "http://s21.com/"},                                                  // 教程 + csp_bili → 排除
		{Name: "阿里┃Zhaozy", API: "csp_Zhaozy", Ext: "http://127.0.0.1:9978/file/token.txt", Type: model.IntPtr(3), Status: model.StatusOK, SourceURL: "http://s22.com/"}, // 本地 token → 排除
		{Name: "🧲迅雷吧", API: "csp_XunLei8", Type: model.IntPtr(3), Status: model.StatusOK, SourceURL: "http://s23.com/"},                                                  // 迅雷下载工具 → 排除
	}
	cfg := b.buildSubscription(sites, nil, 25)
	// 排除体育/教育/磁力/音乐，保留影视/动漫/综艺及通用影视源
	if len(cfg.Sites) != 5 {
		t.Fatalf("排除后期望 5 个影视源，实际 %d: %+v", len(cfg.Sites), cfg.Sites)
	}
	names := map[string]bool{}
	for _, s := range cfg.Sites {
		names[s.Name] = true
	}
	for _, want := range []string{"🎬热播┃影视", "🐻剧圈┃影视", "🐾日本┃动漫", "📺综艺┃热播", "🌞光影┃不卡"} {
		if !names[want] {
			t.Errorf("应保留 %q，实际保留: %v", want, names)
		}
	}
}

func TestBuildSubscriptionNonVodCategoryExclusion(t *testing.T) {
	b := New("", "dist")
	sites := []model.Site{
		{Name: "🎬热播┃影视", Type: model.IntPtr(1), Status: model.StatusOK, SourceURL: "http://ok.com/"},
		{Name: "呦呦 • DJ", Type: model.IntPtr(1), Status: model.StatusOK, SourceURL: "http://s1.com/"},
		{Name: "世界 • 听书", Type: model.IntPtr(1), Status: model.StatusOK, SourceURL: "http://s2.com/"},
		{Name: "养生 • 知识", Type: model.IntPtr(1), Status: model.StatusOK, SourceURL: "http://s3.com/"},
		{Name: "童趣 • 儿童", Type: model.IntPtr(1), Status: model.StatusOK, SourceURL: "http://s4.com/"},
		{Name: "👼宝宝┃儿歌", Type: model.IntPtr(1), Status: model.StatusOK, SourceURL: "http://s5.com/"},
		{Name: "蜻蜓 • FM", Type: model.IntPtr(1), Status: model.StatusOK, SourceURL: "http://s6.com/"},
		{Name: "通用影视", Categories: []string{"听书"}, Type: model.IntPtr(1), Status: model.StatusOK, SourceURL: "http://s7.com/"},
		{Name: "通用影视二", Key: "normal", API: "https://example.com/dj/list", Type: model.IntPtr(1), Status: model.StatusOK, SourceURL: "http://s8.com/"},
	}
	cfg := b.buildSubscription(sites, nil, 25)
	if len(cfg.Sites) != 2 {
		t.Fatalf("期望仅保留 2 个影视源，实际 %d: %+v", len(cfg.Sites), cfg.Sites)
	}
	for _, s := range cfg.Sites {
		if s.Name != "🎬热播┃影视" && s.Name != "通用影视二" {
			t.Errorf("不应保留非影视点播源: %q", s.Name)
		}
	}
}

func TestBuildSubscriptionAdultExclusion(t *testing.T) {
	b := New("", "dist")
	probes := map[string]*model.WhitelistProbe{
		"http://wl-adult.com/api": {Alive: true},
		"http://wl-ok.com/api":    {Alive: true},
	}
	sites := []model.Site{
		{Name: "白名单影视", SourceURL: "http://wl-ok.com/api", Status: model.StatusOK, Tags: []string{"[国内直连]"}},
		{Name: "🔞成人白名单", SourceURL: "http://wl-adult.com/api", Status: model.StatusOK, Tags: []string{"[国内直连]"}},
		{Name: "正常热播影视", SourceURL: "http://ok.com/api", Status: model.StatusOK, Score: 5.0},
		{Name: "🔞午夜剧场", SourceURL: "http://a1.com/api", Status: model.StatusOK, Score: 9.0},
		{Name: "麻豆传媒", SourceURL: "http://a2.com/api", Status: model.StatusOK, Score: 9.0},
		{Name: "资源站A", Key: "4k-av", SourceURL: "http://a3.com/api", Status: model.StatusOK, Score: 9.0},
		{Name: "资源站B", API: "http://sex8.cc/api.php/provide/vod", SourceURL: "http://a4.com/api", Status: model.StatusOK, Score: 9.0},
		{Name: "资源站C", Ext: "https://example.com/porn/list", Type: model.IntPtr(1), Status: model.StatusOK, Score: 9.0},
		{Name: "资源站D", Categories: []string{"伦理片"}, Status: model.StatusOK, Score: 9.0},
		{Name: "正常爬虫", SourceURL: "http://spider-ok.com/", Type: model.IntPtr(3), IsSpider: true},
		{Name: "成人爬虫", SourceURL: "http://spider-adult.com/", Type: model.IntPtr(3), IsSpider: true, API: "csp_Madou"},
	}
	cfg := b.buildSubscription(sites, probes, 25)
	if len(cfg.Sites) != 3 {
		t.Fatalf("期望仅保留 3 个正常站点，实际 %d: %+v", len(cfg.Sites), cfg.Sites)
	}
	names := map[string]bool{}
	for _, s := range cfg.Sites {
		names[s.Name] = true
	}
	for _, want := range []string{"白名单影视", "正常热播影视", "正常爬虫"} {
		if !names[want] {
			t.Errorf("应保留 %q，实际保留: %v", want, names)
		}
	}
}

func TestBuildSubscriptionTopN(t *testing.T) {
	b := New("", "dist")
	var sites []model.Site
	for i := 0; i < 5; i++ {
		sites = append(sites, model.Site{
			Name:      fmt.Sprintf("影视源%d", i),
			SourceURL: fmt.Sprintf("http://s%d.com/api", i),
			Status:    model.StatusOK,
			Score:     float64(i + 1),
		})
	}
	cfg := b.buildSubscription(sites, nil, 3)
	if len(cfg.Sites) != 3 {
		t.Fatalf("期望截取 3 个，实际 %d", len(cfg.Sites))
	}
	// 按评分降序
	if cfg.Sites[0].Score < cfg.Sites[1].Score || cfg.Sites[1].Score < cfg.Sites[2].Score {
		t.Errorf("应按评分降序排列: %+v", cfg.Sites)
	}
}

func TestBuildSubscriptionDefaultTopN(t *testing.T) {
	b := New("", "dist")
	var sites []model.Site
	for i := 0; i < 120; i++ {
		sites = append(sites, model.Site{
			Name:      fmt.Sprintf("影视源%d", i),
			SourceURL: fmt.Sprintf("http://s%d.com/api", i),
			Status:    model.StatusOK,
			Score:     float64(i + 1),
		})
	}
	// topN 缺省（0）时使用默认 50
	cfg := b.buildSubscription(sites, nil, 0)
	if len(cfg.Sites) != defaultTopN {
		t.Fatalf("缺省应截取 %d 个，实际 %d", defaultTopN, len(cfg.Sites))
	}
}

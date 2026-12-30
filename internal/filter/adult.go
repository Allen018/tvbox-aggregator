// Package filter 提供源过滤规则：识别并屏蔽成人色情源，
// 避免其进入源池、自动发现池与最终订阅产物。
package filter

import (
	"net/url"
	"regexp"
	"strings"

	"tvbox-aggregator/internal/model"
)

// adultSubstrings 强特征关键词（中文及成人站点品牌/域名片段）。
// 按小写子串匹配，仅收录误伤率低的词，避免屏蔽正常影视源。
var adultSubstrings = []string{
	// 明确色情/成人内容
	"色情", "情色", "色欲", "色诱", "涩情", "涩涩", "涩片", "涩站", "涩图",
	"黄片", "黄网", "黄色网站", "黄色视频", "黄色电影", "看黄", "毛片", "小黄片",
	"成人", "18禁", "十八禁", "18＋", "🔞", "限制级", "三级片", "三级电影", "三级视频",
	"未满18", "禁止未成年", "工口", "エロ",
	// 性行为与露骨描写
	"性爱", "做爱", "性交", "口交", "肛交", "乳交", "足交", "自慰", "手淫", "射精", "精液",
	"阳具", "阴茎", "阴道", "阴蒂", "潮吹", "性高潮", "巨乳", "爆乳", "美乳",
	"春药", "迷药", "催情", "壮阳", "伟哥", "听话水", "乖乖水",
	"裸聊", "裸舞", "裸体", "裸照", "裸露", "不雅视频", "不雅照", "艳照",
	"强奸", "迷奸", "轮奸", "诱奸", "猥亵", "性侵", "兽交", "人兽", "幼女", "幼齿",
	"乱伦", "换妻", "淫妻", "淫荡", "淫乱", "淫妇", "淫娃", "淫水", "淫叫", "淫片",
	"淫视频", "淫电影", "淫网", "荡妇", "骚妇", "骚货", "骚女", "骚逼", "骚穴", "骚片", "骚视频",
	"嫖娼", "卖淫", "招嫖", "援交", "约炮", "约啪", "楼凤", "外围女", "包养",
	"偷拍", "自拍", "偷窥", "裙底", "探花", "人妻", "少妇", "熟女", "嫩模", "学生妹",
	"制服诱惑", "丝袜诱惑", "美腿诱惑", "女优", "女忧", "番号", "番號",
	"无码", "無碼", "有码", "有碼", "伦理", "写真", "福利", "午夜", "激情", "情欲",
	// 成人动漫/漫画
	"里番", "禁漫", "禁漫天堂", "绅士漫画", "无圣光",
	// 成人品牌/社区/聚合
	"麻豆", "天美传媒", "蜜桃传媒", "星空传媒", "果冻传媒", "精东影业", "皇家华人",
	"兔子先生", "葫芦影业", "杏吧", "性吧", "色花堂", "草榴", "黑料不打烊",
	"糖心", "糖心vlog", "一本道", "东京热",
	"91视频", "91影视", "91大神", "91探花", "91吃瓜", "91黑料", "91porn", "91av",
	"91se", "91tv", "91dy", "91kk", "91sp", "91cg", "51cg", "51吃瓜", "18av",
	"18comic", "jmcomic", "onlyfans", "fansly", "fansone", "fanvue", "porn", "pornhub",
	"hotsex", "xxx", "nude", "naked", "adult", "hentai", "camgirl", "erotic", "milf", "bdsm", "fetish",
	"xvideos", "xhamster", "xnxx", "redtube", "youporn", "brazzers", "bangbros",
	"realitykings", "mofos", "chaturbate", "stripchat", "livejasmin", "bongacams",
	"myfreecams", "camsoda", "spankbang", "eporner", "hqporner", "tnaflix", "drtuber",
	"empflix", "javbus", "javdb", "javlibrary", "javhd", "jable", "missav", "supjav",
	"njav", "manyvids", "avtb", "avmoo", "hanime", "nhentai", "e-hentai", "exhentai",
	"sehuatang", "98tang", "caoliu", "t66y", "sis001", "sex8", "sexinsex", "madou", "tangxin",
	// 已知伪装成普通采集站的成人源域名 / 特征词
	"naixxzy", "jkunzy", "抖阴",
}

var (
	// adultPrefixRe 匹配以成人英文词开头的词（允许后续字母，如 sexual、pornhub）。
	// 前置边界仅排除英文字母，因此 "essex"、"unisex" 不会误匹配。
	adultPrefixRe = regexp.MustCompile(`(^|[^a-z])(sex|porn|nude|naked|adult|hentai|onlyfans|xxx)`)
	// adultTokenRe 匹配独立的英文成人词（如 "4k-av"、"JAV"）。
	adultTokenRe = regexp.MustCompile(`(^|[^a-z0-9])(av|jav|ecchi|nsfw|milf|bdsm|fetish|erotic|erotica|camgirl|webcam|escort|hookup|fansly)([^a-z0-9]|$)`)
	// adultAVNumRe 匹配 av99 / jav123 这类带数字的成人标识。
	adultAVNumRe = regexp.MustCompile(`(^|[^a-z])(av|jav)[0-9]+([^a-z0-9]|$)`)
	// adult18PlusRe 匹配 "18+"，排除 "2018+" 这类年份数字。
	adult18PlusRe = regexp.MustCompile(`(^|[^0-9])18\+`)
	// adultSpecialRe 匹配中文/符号特征（a片、H漫、R18 等），避免英文词内误伤。
	adultSpecialRe = regexp.MustCompile(`(^|[^a-z])(a片|h漫|h动漫|h视频|h电影|h片|h网|r-?18)`)
)

// IsAdultText 判断文本是否包含成人色情特征关键词（大小写不敏感，兼容 URL 编码）。
func IsAdultText(text string) bool {
	if text == "" {
		return false
	}
	for _, candidate := range decodedCandidates(text) {
		if isAdultLower(strings.ToLower(candidate)) {
			return true
		}
	}
	return false
}

// decodedCandidates 返回原文及至多两层 URL 解码结果，用于识别编码后的关键词。
func decodedCandidates(text string) []string {
	out := []string{text}
	cur := text
	for i := 0; i < 2; i++ {
		decoded, err := url.QueryUnescape(cur)
		if err != nil || decoded == cur {
			break
		}
		out = append(out, decoded)
		cur = decoded
	}
	return out
}

func isAdultLower(s string) bool {
	for _, kw := range adultSubstrings {
		if strings.Contains(s, kw) {
			return true
		}
	}
	return adultPrefixRe.MatchString(s) ||
		adultTokenRe.MatchString(s) ||
		adultAVNumRe.MatchString(s) ||
		adult18PlusRe.MatchString(s) ||
		adultSpecialRe.MatchString(s)
}

// IsAdultURL 判断 URL 是否指向成人色情站点/内容；
// 除文本特征外，额外识别域名中的 av / av99 等独立标签。
func IsAdultURL(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return false
	}
	if IsAdultText(raw) {
		return true
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host == "" {
		return false
	}
	for _, label := range strings.FieldsFunc(host, func(r rune) bool {
		return r == '.' || r == '-' || r == '_'
	}) {
		if label == "av" {
			return true
		}
		if strings.HasPrefix(label, "av") && allDigits(label[2:]) {
			return true
		}
	}
	return false
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// isAdultValue 同时按文本与 URL 规则检测单个字段。
func isAdultValue(s string) bool {
	return IsAdultText(s) || IsAdultURL(s)
}

// IsAdultSite 判断输出站点（含名称、key、api、ext、jar 与分类）是否属于成人色情源。
func IsAdultSite(s model.Site) bool {
	for _, v := range []string{s.Name, s.Key, s.API, s.Ext, s.Jar, s.Spider, s.Group, s.SourceURL} {
		if isAdultValue(v) {
			return true
		}
	}
	for _, c := range s.Categories {
		if isAdultValue(c) {
			return true
		}
	}
	return false
}

// IsAdultSource 判断源池配置项是否属于成人色情源。
func IsAdultSource(src model.SourceConfig) bool {
	for _, v := range []string{src.Name, src.Key, src.URL, src.API, src.Category, src.Spider, src.Jar, src.Ext} {
		if isAdultValue(v) {
			return true
		}
	}
	for _, c := range src.Categories {
		if isAdultValue(c) {
			return true
		}
	}
	for _, v := range src.Headers {
		if isAdultValue(v) {
			return true
		}
	}
	return false
}

// IsAdultWhitelist 判断白名单条目是否属于成人色情源。
func IsAdultWhitelist(e model.WhitelistEntry) bool {
	for _, v := range []string{e.Name, e.URL, e.Note} {
		if isAdultValue(v) {
			return true
		}
	}
	for _, v := range e.Headers {
		if isAdultValue(v) {
			return true
		}
	}
	return false
}

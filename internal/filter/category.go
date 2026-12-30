package filter

import (
	"regexp"
	"strings"

	"tvbox-aggregator/internal/model"
)

// nonVodKeywords 非影视点播内容类别关键词。
// 覆盖教育/少儿、音频/音乐/DJ、养生健康、网盘/磁力、工具/直播等类别，
// 在订阅提取与最终清洗阶段剔除。
var nonVodKeywords = []string{
	// 教育 / 少儿 / 亲子
	"教育", "课堂", "课程", "培训", "考试", "小学", "初中", "高中",
	"少儿", "儿童", "幼儿", "儿歌", "童谣", "早教", "胎教", "母婴", "宝宝", "亲子", "育儿", "启蒙", "教学",
	// 音频 / 音乐 / 曲艺
	"音乐", "mv", "ktv", "舞曲", "广场舞", "舞蹈", "听书", "评书", "有声",
	"相声", "小品", "戏曲", "电台", "广播", "音悦台", "酷狗", "歌词",
	// 养生 / 健康 / 知识
	"养生", "保健", "健康", "医学", "中医", "健身", "瑜伽", "知识",
	// 网盘
	"网盘", "云盘", "夸克", "夸父", "百度云", "阿里云盘", "alist", "alips", "分享", "聚盘", "盘他",
	// 磁力
	"磁力", "6v",
	// 体育
	"体育", "看球", "足球", "篮球", "赛事",
	// 央视 / 直播
	"央视", "直播",
	// 工具 / 存储
	"本地存储", "云搜", "小纸条", "Up搜",
	// 哔哩系 / 推送 / 搜索类（非点播影视源）
	"哔哩", "推送", "搜索",
	// 网盘类：泛匹配“盘”字（四盘/多盘/网盘等）与已知网盘系列“玩偶”
	"盘", "玩偶",
	// 非点播工具/商店类
	"应用", "應用", "商店", "急救", "配置中心", "设置", "工具箱", "书架", "小说", "漫画",
	// 教程/下载工具/直播转点播
	"教程", "迅雷", "转点播",
}

// nonVodTokenRe 匹配独立的英文非点播标识（如 DJ、FM），
// 避免误伤 adjust、platform 等普通英文词。
var nonVodTokenRe = regexp.MustCompile(`(^|[^a-z0-9])(dj|fm)([^a-z0-9]|$)`)

// IsNonVodText 判断文本是否属于非影视点播类别（大小写不敏感）。
func IsNonVodText(text string) bool {
	if text == "" {
		return false
	}
	lower := strings.ToLower(text)
	for _, kw := range nonVodKeywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return nonVodTokenRe.MatchString(lower)
}

// IsNonVodSite 判断输出站点（名称/key/分组/分类）是否属于非影视点播类别。
func IsNonVodSite(s model.Site) bool {
	for _, v := range []string{s.Name, s.Key, s.Group} {
		if IsNonVodText(v) {
			return true
		}
	}
	for _, c := range s.Categories {
		if IsNonVodText(c) {
			return true
		}
	}
	return false
}

// IsNonVodSource 判断源配置（名称/key/分组/分类）是否属于非影视点播类别。
func IsNonVodSource(src model.SourceConfig) bool {
	for _, v := range []string{src.Name, src.Key, src.Category} {
		if IsNonVodText(v) {
			return true
		}
	}
	for _, c := range src.Categories {
		if IsNonVodText(c) {
			return true
		}
	}
	return false
}

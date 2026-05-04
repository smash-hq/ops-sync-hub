package utils

import "strings"

// ParseUAPlatform 尽量匹配 UA 来源，优先匹配 App，再匹配浏览器
// 策略：先具体（App），后抽象（浏览器），顺序即优先级
func ParseUAPlatform(ua string) string {
	if ua == "" {
		return "unknown"
	}

	// 统一转为小写，简化判断
	ua = strings.ToLower(ua)

	// 👇 第一优先级：主流 App（顺序重要！具体 > 抽象）
	switch {
	case strings.Contains(ua, "micromessenger"):
		if strings.Contains(ua, "wxwork") {
			return "wecom" // 企业微信
		}
		return "wechat" // 微信

	case strings.Contains(ua, "quark/"):
		return "quark" // 夸克浏览器

	case strings.Contains(ua, "alipay"):
		return "alipay" // 支付宝

	case strings.Contains(ua, "dingtalk"):
		return "dingtalk" // 钉钉

	case strings.Contains(ua, "lark") || strings.Contains(ua, "feishu"):
		return "feishu" // 飞书

	case strings.Contains(ua, "qq/") || strings.Contains(ua, "mqqbrowser"):
		return "qq" // QQ / QQ浏览器

	case strings.Contains(ua, "ucbrowser"):
		return "uc" // UC浏览器

	case strings.Contains(ua, "baiduboxapp") || strings.Contains(ua, "baidubrowser"):
		return "baidu" // 百度 App

	case strings.Contains(ua, "taobao"):
		return "taobao" // 淘宝

	case strings.Contains(ua, "pinduoduo") || strings.Contains(ua, "pddwebview"):
		return "pinduoduo" // 拼多多

	case strings.Contains(ua, "toutiao") || strings.Contains(ua, "bytedance"):
		return "toutiao" // 今日头条

	case strings.Contains(ua, "kuaishou") || strings.Contains(ua, "kswebview"):
		return "kuaishou" // 快手

	case strings.Contains(ua, "miuibrowser"):
		return "miui" // 小米浏览器

	case strings.Contains(ua, "huaweibrowser"):
		return "huawei" // 华为浏览器
	}

	// 👇 第二优先级：系统级浏览器（排除 App WebView 环境）
	// 注意：这些浏览器只有在“独立 App”中才匹配，避免被 App 内嵌 WebView 误判

	// 判断是否在 App 的 WebView 中（用于排除）
	inApp := func() bool {
		return strings.Contains(ua, "micromessenger") ||
			strings.Contains(ua, "alipay") ||
			strings.Contains(ua, "dingtalk") ||
			strings.Contains(ua, "qq/") ||
			strings.Contains(ua, "taobao") ||
			strings.Contains(ua, "pinduoduo") ||
			strings.Contains(ua, "quark") ||
			strings.Contains(ua, "ucbrowser")
	}

	switch {
	case strings.Contains(ua, "edg/"):
		if !inApp() {
			return "edge"
		}

	case strings.Contains(ua, "chrome/") && !strings.Contains(ua, "edg/"):
		if !inApp() {
			return "chrome"
		}

	case strings.Contains(ua, "safari/") && !strings.Contains(ua, "chrome/"):
		// Safari 特征：有 Safari 但无 Chrome（排除 Chrome for iOS）
		if !inApp() {
			return "safari"
		}

	case strings.Contains(ua, "firefox/"):
		if !inApp() {
			return "firefox"
		}
	case strings.Contains(ua, "apifox/"):
		if !inApp() {
			return "apifox"
		}

	}

	// 默认未知
	return "unknown"
}

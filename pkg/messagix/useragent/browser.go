package useragent

import (
	"regexp"
	"strings"
)

// Browser is the desktop browser a messagix client presents itself as: the user agent
// and the client hints that go with it.
type Browser struct {
	UserAgent            string
	SecCHUserAgent       string
	SecCHFullVersionList string
	SecCHPlatform        string
	SecCHPlatformVersion string
	OSName               string
}

// Default is the browser described by this package's constants.
var Default = Browser{
	UserAgent:            UserAgent,
	SecCHUserAgent:       SecCHUserAgent,
	SecCHFullVersionList: SecCHFullVersionList,
	SecCHPlatform:        SecCHPlatform,
	SecCHPlatformVersion: SecCHPlatformVersion,
	OSName:               OSName,
}

var chromeVersionRegex = regexp.MustCompile(`Chrome/(\d+)\.(\d+\.\d+\.\d+)`)

// FromUserAgent returns the browser for a desktop Chrome user agent, so a client can
// present the same user agent as the browser its cookies come from. The client hints
// are derived from the user agent: Chrome's major version and the platform. The full
// version and the platform version are not in a reduced user agent, so they are the
// major version with zeros and empty. An empty or non-Chrome user agent gives Default.
func FromUserAgent(ua string) Browser {
	match := chromeVersionRegex.FindStringSubmatch(ua)
	if match == nil {
		return Default
	}
	major, full := match[1], match[1]+"."+match[2]
	osName := platformOf(ua)
	return Browser{
		UserAgent:            ua,
		SecCHUserAgent:       `"Not-A.Brand";v="99", "Google Chrome";v="` + major + `", "Chromium";v="` + major + `"`,
		SecCHFullVersionList: `"Not-A.Brand";v="99.0.0.0", "Google Chrome";v="` + full + `", "Chromium";v="` + full + `"`,
		SecCHPlatform:        `"` + osName + `"`,
		SecCHPlatformVersion: `""`,
		OSName:               osName,
	}
}

func platformOf(ua string) string {
	switch {
	case strings.Contains(ua, "Windows"):
		return "Windows"
	case strings.Contains(ua, "Macintosh"), strings.Contains(ua, "Mac OS X"):
		return "macOS"
	case strings.Contains(ua, "CrOS"):
		return "Chrome OS"
	default:
		return "Linux"
	}
}

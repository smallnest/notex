package backend

import (
	"strings"

	"github.com/gin-gonic/gin"
)

// Supported UI / output languages.
const (
	LangZH = "zh"
	LangEN = "en"
)

// LangHeader is the request header the frontend uses to pass the selected language.
const LangHeader = "X-Notex-Lang"

// normalizeLang maps a language tag (e.g. "en-US", "zh-CN", "EN") to a supported
// language code, or "" if it is not supported.
func normalizeLang(lang string) string {
	l := strings.ToLower(strings.TrimSpace(lang))
	switch {
	case strings.HasPrefix(l, "en"):
		return LangEN
	case strings.HasPrefix(l, "zh"):
		return LangZH
	default:
		return ""
	}
}

// requestLang returns the language for a request: the X-Notex-Lang header if
// it names a supported language, otherwise the configured default, otherwise Chinese.
func (s *Server) requestLang(c *gin.Context) string {
	if lang := normalizeLang(c.GetHeader(LangHeader)); lang != "" {
		return lang
	}
	if s.cfg.DefaultLanguage != "" {
		return s.cfg.DefaultLanguage
	}
	return LangZH
}

// pick returns en when lang is English, otherwise zh.
func pick(lang, zh, en string) string {
	if lang == LangEN {
		return en
	}
	return zh
}

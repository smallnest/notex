package backend

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestNormalizeLang(t *testing.T) {
	cases := map[string]string{
		"en": LangEN, "EN": LangEN, "en-US": LangEN, " en ": LangEN,
		"zh": LangZH, "zh-CN": LangZH, "zh-TW": LangZH,
		"": "", "fr": "", "ja-JP": "",
	}
	for in, want := range cases {
		if got := normalizeLang(in); got != want {
			t.Errorf("normalizeLang(%q) = %q, want %q", in, got, want)
		}
	}
}

var (
	placeholderRe = regexp.MustCompile(`\{\{?\s*\.?(\w+)\s*\}?\}`)
	hanRe         = regexp.MustCompile(`\p{Han}`)
)

func placeholders(s string) []string {
	var out []string
	for _, m := range placeholderRe.FindAllStringSubmatch(s, -1) {
		if !slices.Contains(out, m[1]) {
			out = append(out, m[1])
		}
	}
	slices.Sort(out)
	return out
}

// The English prompts must take the same template variables as the Chinese ones
// and must not contain Chinese text.
func TestEnglishPromptsMatchChinese(t *testing.T) {
	types := []string{"summary", "faq", "study_guide", "outline", "podcast", "timeline", "glossary",
		"quiz", "mindmap", "infograph", "ppt", "custom", "insight", "data_table", "data_chart", "unknown"}

	pairs := map[string][2]string{
		"chat":     {chatSystemPrompt(LangZH), chatSystemPrompt(LangEN)},
		"overview": {notebookOverviewPrompt(LangZH), notebookOverviewPrompt(LangEN)},
	}
	for _, typ := range types {
		pairs[typ] = [2]string{
			getTransformationPromptWithStyle(typ, "", LangZH),
			getTransformationPromptWithStyle(typ, "", LangEN),
		}
	}

	for name, p := range pairs {
		zh, en := p[0], p[1]
		if typ := name; typ != "infograph" && zh == en {
			t.Errorf("%s: English prompt is identical to Chinese prompt", name)
		}
		if hanRe.MatchString(en) {
			t.Errorf("%s: English prompt contains Chinese text", name)
		}
		if got, want := placeholders(en), placeholders(zh); !slices.Equal(got, want) {
			t.Errorf("%s: placeholders = %v, want %v", name, got, want)
		}
	}
}

func TestInfographStyleLocalizedText(t *testing.T) {
	for id, style := range InfographStyles {
		name, desc := style.LocalizedText(LangEN)
		if name == "" || desc == "" || hanRe.MatchString(name+desc) {
			t.Errorf("style %s: missing or non-English text: %q / %q", id, name, desc)
		}
		if name, _ := style.LocalizedText(LangZH); name != style.Name {
			t.Errorf("style %s: zh name = %q, want %q", id, name, style.Name)
		}
	}
}

func TestServeIndexAndStylesUseLanguage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s := &Server{cfg: Config{DefaultLanguage: LangEN}}
	r := gin.New()
	r.GET("/", s.serveIndex)
	r.GET("/styles", s.handleListInfographStyles)

	get := func(path, lang string) string {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if lang != "" {
			req.Header.Set(LangHeader, lang)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("GET %s: status %d", path, w.Code)
		}
		return w.Body.String()
	}

	if body := get("/", ""); !strings.Contains(body, `<html lang="zh-CN" data-default-lang="en">`) {
		t.Errorf("index.html does not carry the default language")
	}
	if body := get("/styles", ""); !strings.Contains(body, `"Hand-drawn Paper Craft"`) {
		t.Errorf("styles without header should use the default language (en)")
	}
	if body := get("/styles", "zh-CN"); !strings.Contains(body, `"手绘纸艺风格"`) {
		t.Errorf("styles with zh header should be Chinese")
	}
}

// With DEFAULT_LANGUAGE unset, the page lets the browser decide and API calls
// without a language header fall back to Chinese.
func TestAutoLanguage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s := &Server{cfg: Config{}}
	r := gin.New()
	r.GET("/", s.serveIndex)
	r.GET("/styles", s.handleListInfographStyles)

	for path, want := range map[string]string{
		"/":       `<html lang="zh-CN" data-default-lang="">`,
		"/styles": `"手绘纸艺风格"`,
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("GET %s: missing %s", path, want)
		}
	}
}

package botinteraction

import (
	"testing"

	lark "github.com/larksuite/oapi-sdk-go/v3"
)

func TestFeishuOpenBaseURL(t *testing.T) {
	cases := map[string]string{
		"":                            lark.FeishuBaseUrl,
		"feishu":                      lark.FeishuBaseUrl,
		"lark":                        lark.LarkBaseUrl,
		" Lark ":                      lark.LarkBaseUrl,
		"https://open.larksuite.com/": "https://open.larksuite.com",
		"bogus":                       lark.FeishuBaseUrl,
	}
	for in, want := range cases {
		if got := feishuOpenBaseURL(in); got != want {
			t.Errorf("feishuOpenBaseURL(%q) = %q, want %q", in, got, want)
		}
	}
}

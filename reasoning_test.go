package reasoning

import "testing"

func TestNormalizeProfiles(t *testing.T) {
	cases := []struct {
		value   string
		profile Profile
		want    string
	}{
		{"none", Generic, "low"},
		{"minimal", Generic, "low"},
		{"medium", Generic, "medium"},
		{"max", Generic, "xhigh"},
		{"none", ThinkingRequired, "minimal"},
		{"off", ThinkingRequired, "minimal"},
		{"xhigh", ThinkingRequired, "xhigh"},
		{"minimal", NoneLowHighMax, "low"},
		{"medium", NoneLowHighMax, "high"},
		{"xhigh", NoneLowHighMax, "max"},
		{"none", NoneLowHighMax, "none"},
		{"none", OpenAI, "minimal"},
		{"max", OpenAI, "xhigh"},
		{" HIGH ", Passthrough, "high"},
		{"", Generic, ""},
	}
	for _, c := range cases {
		if got := Normalize(c.value, c.profile); got != c.want {
			t.Errorf("Normalize(%q, %s) = %q, want %q", c.value, c.profile, got, c.want)
		}
	}
}

func TestProfileForHost(t *testing.T) {
	cases := map[string]Profile{
		"https://api.tokenrouter.com/v1": NoneLowHighMax,
		"api.subq.ai":                    ThinkingRequired,
		"https://api.meta.ai/v1":         ThinkingRequired,
		"https://api.openai.com/v1":      OpenAI,
		"https://example.com/v1":         Generic,
	}
	for host, want := range cases {
		if got := ProfileForHost(host); got != want {
			t.Errorf("ProfileForHost(%q) = %s, want %s", host, got, want)
		}
	}
}

func TestApply(t *testing.T) {
	body := map[string]any{
		"model":            "some-model",
		"reasoning_effort": "medium",
		"reasoning":        map[string]any{"effort": "xhigh"},
	}
	if !ApplyForHost(body, "api.tokenrouter.com") {
		t.Fatal("ApplyForHost reported no change")
	}
	if body["reasoning_effort"] != "high" {
		t.Errorf("reasoning_effort = %v, want high", body["reasoning_effort"])
	}
	if got := body["reasoning"].(map[string]any)["effort"]; got != "max" {
		t.Errorf("reasoning.effort = %v, want max", got)
	}
	untouched := map[string]any{"reasoning_effort": "low"}
	if Apply(untouched, Generic) {
		t.Error("Apply reported a change for an already valid value")
	}
}

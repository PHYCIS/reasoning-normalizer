// Package reasoning normalizes reasoning effort values across LLM
// providers that each speak a different dialect.
//
// Agent clients send values like none, minimal, medium, and xhigh.
// Providers accept different subsets: some reject thinking being turned
// off, some reject minimal, some only know none, low, high, and max.
// The mismatch surfaces as HTTP 400 from the upstream, which gateways
// often mask as a generic provider unavailable error, so sessions look
// randomly broken depending on the thinking level the client picked.
//
// Normalize maps any client value onto the closest value a provider
// profile accepts. Apply rewrites both reasoning_effort and the nested
// reasoning.effort shape inside a request body map.
package reasoning

import "strings"

// Profile is one provider dialect of reasoning effort.
type Profile string

const (
	// Generic fits most OpenAI compatible upstreams, including GPT class
	// models: none and minimal are rejected, low is the floor.
	Generic Profile = "generic"
	// ThinkingRequired fits providers that refuse to disable thinking,
	// such as SubQ and Muse Spark: none becomes minimal.
	ThinkingRequired Profile = "thinking-required"
	// NoneLowHighMax fits providers that accept only none, low, high,
	// and max, such as TokenRouter.
	NoneLowHighMax Profile = "none-low-high-max"
	// OpenAI fits the OpenAI reasoning models: minimal, low, medium,
	// high, and xhigh on newer models. None becomes minimal.
	OpenAI Profile = "openai"
	// Passthrough leaves values untouched, for providers you have not
	// profiled yet.
	Passthrough Profile = "passthrough"
)

// Canonical returns the client value in canonical form: lower case,
// trimmed, with common synonyms folded. Off, disabled, and disable all
// mean none. Extra high spellings mean xhigh. Unknown values pass
// through unchanged so callers can decide.
func Canonical(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "off", "disabled", "disable", "no", "false":
		return "none"
	case "extra-high", "extra_high", "extrahigh", "max-thinking":
		return "xhigh"
	default:
		return strings.ToLower(strings.TrimSpace(value))
	}
}

// Normalize maps a client reasoning effort onto the closest value the
// profile accepts. Empty stays empty, so a client that sent nothing
// keeps the provider default.
func Normalize(value string, profile Profile) string {
	v := Canonical(value)
	if v == "" {
		return ""
	}
	switch profile {
	case Generic:
		switch v {
		case "none", "minimal":
			return "low"
		case "max":
			return "xhigh"
		default:
			return v
		}
	case ThinkingRequired:
		if v == "none" {
			return "minimal"
		}
		if v == "max" {
			return "xhigh"
		}
		return v
	case NoneLowHighMax:
		switch v {
		case "none", "low", "high", "max":
			return v
		case "minimal":
			return "low"
		case "medium":
			return "high"
		case "xhigh":
			return "max"
		default:
			return v
		}
	case OpenAI:
		switch v {
		case "none":
			return "minimal"
		case "max":
			return "xhigh"
		default:
			return v
		}
	default:
		return v
	}
}

// ProfileForHost picks a profile from a provider base URL or host name.
// Known dialects match by substring. Everything else gets Generic, the
// safest floor for OpenAI compatible upstreams.
func ProfileForHost(host string) Profile {
	h := strings.ToLower(host)
	switch {
	case strings.Contains(h, "tokenrouter.com"):
		return NoneLowHighMax
	case strings.Contains(h, "subq.ai"), strings.Contains(h, "meta.ai"):
		return ThinkingRequired
	case strings.Contains(h, "openai.com"):
		return OpenAI
	default:
		return Generic
	}
}

// Apply rewrites reasoning effort inside a decoded request body, in
// place. It handles the flat reasoning_effort field and the nested
// reasoning.effort object, and reports whether anything changed.
func Apply(body map[string]any, profile Profile) bool {
	changed := false
	if raw, ok := body["reasoning_effort"].(string); ok {
		if next := Normalize(raw, profile); next != raw {
			body["reasoning_effort"] = next
			changed = true
		}
	}
	if nested, ok := body["reasoning"].(map[string]any); ok {
		if raw, ok := nested["effort"].(string); ok {
			if next := Normalize(raw, profile); next != raw {
				nested["effort"] = next
				changed = true
			}
		}
	}
	return changed
}

// ApplyForHost is Apply with the profile chosen from the provider host.
func ApplyForHost(body map[string]any, host string) bool {
	return Apply(body, ProfileForHost(host))
}

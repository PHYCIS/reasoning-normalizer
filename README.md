<div align="center">

<img src="assets/banner.svg" alt="Reasoning Normalizer" width="100%"/>

# Reasoning Normalizer

*One reasoning effort vocabulary for every provider.*

[![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue?style=flat-square)](LICENSE)
[![Tests](https://img.shields.io/badge/tests-passing-brightgreen?style=flat-square)](reasoning_test.go)
[![Dependencies](https://img.shields.io/badge/dependencies-zero-success?style=flat-square)](go.mod)

</div>

Agent clients send thinking levels like `none`, `minimal`, `medium`, and `xhigh`. Providers each accept a different subset:

- GPT class upstreams reject `none` and `minimal`. The floor is `low`.
- Some providers refuse to disable thinking at all. `none` must become `minimal`.
- Some accept only `none`, `low`, `high`, and `max`. `minimal`, `medium`, and `xhigh` all fail.

The mismatch returns HTTP 400 from the upstream. Gateways often mask that as a generic provider unavailable error, so a session looks randomly broken depending on the thinking level the client happened to pick. This package maps any client value onto the closest value each provider dialect accepts, before the request leaves your gateway.

## Quick start

```bash
go get github.com/PHYCIS/reasoning-normalizer
```

```go
package main

import reasoning "github.com/PHYCIS/reasoning-normalizer"

// In your gateway, right before forwarding the request:
body := map[string]any{
	"model":            "some-model",
	"reasoning_effort": "medium",
}
reasoning.ApplyForHost(body, "api.tokenrouter.com")
// body["reasoning_effort"] is now "high"
```

`Apply` rewrites both shapes clients use: the flat `reasoning_effort` field and the nested `reasoning.effort` object. Empty stays empty, so a client that sent nothing keeps the provider default.

## Profiles

| Profile | Accepted values | Mapping |
| --- | --- | --- |
| `Generic` | low, medium, high, xhigh | none and minimal become low, max becomes xhigh |
| `ThinkingRequired` | minimal to xhigh | none becomes minimal |
| `NoneLowHighMax` | none, low, high, max | minimal becomes low, medium becomes high, xhigh becomes max |
| `OpenAI` | minimal, low, medium, high, xhigh | none becomes minimal, max becomes xhigh |
| `Passthrough` | anything | canonical form only |

`ProfileForHost` picks the profile from the provider host: TokenRouter gets `NoneLowHighMax`, SubQ and Meta AI get `ThinkingRequired`, OpenAI gets `OpenAI`, and everything else gets `Generic`, the safest floor for OpenAI compatible upstreams.

Synonyms fold first: `off`, `disabled`, and `disable` mean `none`. Extra high spellings mean `xhigh`. Case and stray spaces are cleaned.

## Proven in production

These exact mappings run in a production AI gateway serving agent traffic around the clock. Each profile exists because a real provider rejected a real client value: thinking cannot be disabled errors, minimal rejected by GPT class models, and a provider that knows only none, low, high, and max. After normalization, every thinking level from none to xhigh answers successfully on every routed provider.

## Notes

- The package rewrites values, it does not invent them. A client that sends no reasoning effort keeps the provider default.
- Unknown values pass through in canonical form. If a provider adds a new level, your gateway forwards it instead of silently downgrading.
- Pair it with a model auditor to discover which values each provider actually accepts, then pin the profile per provider.

## License

MIT. See [LICENSE](LICENSE).

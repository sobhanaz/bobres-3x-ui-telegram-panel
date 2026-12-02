package notify

import (
	"encoding/base64"
	"encoding/json"
	"net/url"
	"strings"
)

// pickConfig chooses the config that goes to a customer on its own (the direct config of a delivery). match is the owner's
// setting delivery.config_match: words (separated by commas or line breaks) to look for in a config's name, or a port written
// with a colon (":8101") that the config connects to; the first config that has any of them is the one. With no words, or when
// no config has one, it is the service's first config. configs is not empty.
func pickConfig(configs []string, match string) string {
	words := matchWords(match)
	if len(words) == 0 {
		return configs[0]
	}
	for _, c := range configs {
		name := strings.ToLower(configName(c))
		port := configPort(c)
		for _, w := range words {
			if p, ok := portWord(w); ok {
				if port == p {
					return c
				}
				continue
			}
			if strings.Contains(name, w) {
				return c
			}
		}
	}
	return configs[0]
}

// matchWords are the lower-case words of the setting: separated by commas (Persian ones too), semicolons or line breaks.
func matchWords(match string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(match, func(r rune) bool { return r == ',' || r == '،' || r == ';' || r == '\n' }) {
		if w = strings.ToLower(strings.TrimSpace(w)); w != "" {
			out = append(out, w)
		}
	}
	return out
}

// portWord reports a word that names a port: a colon and one to five digits (":8101"), the way the panel shows an inbound's address. The
// inbound's own id is in no share link, but its port is, and an owner knows it.
func portWord(w string) (string, bool) {
	d, ok := strings.CutPrefix(w, ":")
	if !ok || d == "" || len(d) > 5 {
		return "", false
	}
	for _, r := range d {
		if r < '0' || r > '9' {
			return "", false
		}
	}
	return d, true
}

// configPort is the port a share link connects to: the one after the host of a vless, trojan, ss or hysteria link, or the "port" of a vmess
// link's payload. Empty when the link has none (or is not one this can read).
func configPort(link string) string {
	if rest, ok := strings.CutPrefix(link, "vmess://"); ok {
		if i := strings.IndexAny(rest, "#?"); i >= 0 {
			rest = rest[:i]
		}
		var v struct {
			Port json.RawMessage `json:"port"`
		}
		raw := vmessRaw(rest)
		if raw == nil || json.Unmarshal(raw, &v) != nil {
			return ""
		}
		return strings.Trim(strings.TrimSpace(string(v.Port)), `"`) // a number or a string, depending on the panel
	}
	link, _, _ = strings.Cut(link, "#") // the name may hold anything, even an invalid escape
	u, err := url.Parse(link)
	if err != nil {
		return ""
	}
	return u.Port()
}

// configName is the name a share link carries, as the panel shows it (the inbound's remark and the client's name): the text after
// the "#" of a vless, trojan, ss or hysteria link, or the "ps" of a vmess link (base64 of a JSON object). Empty when there is none.
func configName(link string) string {
	if rest, ok := strings.CutPrefix(link, "vmess://"); ok {
		return vmessName(rest)
	}
	_, frag, ok := strings.Cut(link, "#")
	if !ok {
		return ""
	}
	if name, err := url.PathUnescape(frag); err == nil {
		return name
	}
	return frag
}

// vmessName is the "ps" field of a vmess link's payload; the base64 comes padded or not, standard or URL-safe.
func vmessName(payload string) string {
	if i := strings.IndexAny(payload, "#?"); i >= 0 { // a fragment some panels add after the payload
		if payload[i] == '#' {
			if name, err := url.PathUnescape(payload[i+1:]); err == nil && name != "" {
				return name
			}
		}
		payload = payload[:i]
	}
	raw := vmessRaw(payload)
	var v struct {
		PS string `json:"ps"`
	}
	if raw == nil || json.Unmarshal(raw, &v) != nil {
		return ""
	}
	return v.PS
}

// vmessRaw is a vmess link's payload decoded (the JSON object), nil when it is not base64.
func vmessRaw(payload string) []byte {
	payload = strings.TrimRight(payload, "=")
	for _, enc := range []*base64.Encoding{base64.RawStdEncoding, base64.RawURLEncoding} {
		if b, err := enc.DecodeString(payload); err == nil {
			return b
		}
	}
	return nil
}

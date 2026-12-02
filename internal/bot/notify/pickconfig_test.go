package notify

import (
	"encoding/base64"
	"strconv"
	"strings"
	"testing"

	corev1 "github.com/sobhanaz/bobres-3x-ui-telegram-panel/gen/proto/core/v1"
)

func vmessLink(ps string) string {
	return "vmess://" + base64.StdEncoding.EncodeToString([]byte(`{"v":"2","ps":"`+ps+`","add":"h.example","port":"443","id":"u"}`))
}

// A config's name is what the panel shows after the "#" of the link (percent-encoded), or the ps of a vmess link.
func TestConfigName(t *testing.T) {
	for _, c := range []struct{ link, want string }{
		{"vless://u@h.example:443?type=tcp#Turkey-abc", "Turkey-abc"},
		{"vless://u@h.example:443?type=tcp#%F0%9F%87%B9%F0%9F%87%B7%20Turkey-abc", "🇹🇷 Turkey-abc"},
		{"trojan://p@h.example:443#Germany%201", "Germany 1"},
		{"vless://u@h.example:443?type=tcp", ""},
		{"vless://u@h.example:443#%zz", "%zz"}, // not valid percent-encoding: as it is
		{vmessLink("Turkey-vmess"), "Turkey-vmess"},
		{strings.TrimRight(vmessLink("Turkey-vmess"), "="), "Turkey-vmess"}, // unpadded
		{"vmess://not-base64!", ""},
	} {
		if got := configName(c.link); got != c.want {
			t.Errorf("configName(%q) = %q, want %q", c.link, got, c.want)
		}
	}
}

// The config sent on its own is the first whose name has one of the owner's words, and the first config when there are none or nothing matches.
func TestPickConfig(t *testing.T) {
	de := "vless://u@de.example:443#Germany-abc"
	tr := "vless://u@tr.example:443#%F0%9F%87%B9%F0%9F%87%B7%20Turkey-abc"
	tr2 := "vless://u@tr2.example:443#Turkey-2-abc"
	nl := vmessLink("Netherlands-abc")
	all := []string{de, tr, tr2, nl}

	for _, c := range []struct {
		match   string
		configs []string
		want    string
	}{
		{"", all, de},                    // no words: the first, as before
		{" , ;\n", all, de},              // only separators
		{"turkey", all, tr},              // the first Turkey config
		{"TURKEY", all, tr},              // any case
		{"turkey-2", all, tr2},           // a longer word picks a given one
		{"🇹🇷", all, tr},                  // a flag
		{"france, netherlands", all, nl}, // the first word that matches nothing is skipped, the next one finds a config
		{"france", all, de},              // nothing matches: the first
		{"turkey", []string{de}, de},     // a service with no Turkey config
		{"،turkey،", all, tr},            // Persian commas
	} {
		if got := pickConfig(c.configs, c.match); got != c.want {
			t.Errorf("pickConfig(match %q) = %q, want %q", c.match, got, c.want)
		}
	}
}

// With delivery.config_match set, the customer gets the subscription link in the ready message and, on its own, the Turkey config, not the first one.
func TestDeliverySendsTheMatchingConfig(t *testing.T) {
	n, core, tgf, set := bundleNotifier(t)
	core.links = &corev1.SubscriptionLinks{ConfigLinks: []string{
		"vless://u@de.example:443?security=tls#Germany-abc",
		"vless://u@tr.example:443?security=tls#Turkey-abc",
	}}
	set.Replace(map[string]string{"delivery.config_match": "turkey"})
	deliver(t, n, purchase())
	got := tgf.take()
	if len(got) != 2 {
		t.Fatalf("%d messages: %+v", len(got), got)
	}
	if !strings.Contains(got[0].text, "https://sub.example.com/sub/x") {
		t.Errorf("the ready message carries the subscription link: %q", got[0].text)
	}
	if !strings.Contains(got[1].text, "Turkey-abc") || strings.Contains(got[1].text, "Germany") {
		t.Errorf("the direct config is the Turkey one: %q", got[1].text)
	}

	// Without the setting, the first config, as before.
	set.Replace(map[string]string{})
	deliver(t, n, purchase())
	if got := tgf.take(); len(got) != 2 || !strings.Contains(got[1].text, "Germany-abc") {
		t.Errorf("no setting: %+v", got)
	}
}

// vmessLinkOnPort is a vmess link whose payload has the port as a number (some panels write a string, some a number).
func vmessLinkOnPort(ps string, port int) string {
	return "vmess://" + base64.StdEncoding.EncodeToString([]byte(`{"v":"2","ps":"`+ps+`","add":"h.example","port":`+strconv.Itoa(port)+`,"id":"u"}`))
}

// A config's port is what comes after the host of its link, or the port of a vmess payload.
func TestConfigPort(t *testing.T) {
	for _, c := range []struct{ link, want string }{
		{"vless://u@h.example:8101?type=tcp&security=tls#turkey-tcp-tls", "8101"},
		{"trojan://p@h.example:8102#Germany%201", "8102"},
		{"ss://YWVzOnB3@h.example:8388#n", "8388"},
		{"vless://u@[2001:db8::1]:8443?type=tcp#v6", "8443"},
		{"vless://u@h.example?type=tcp#no-port", ""},
		{"vless://u@h.example:443#%zz", "443"}, // a name with an invalid escape does not hide the port
		{vmessLink("string-port"), "443"},
		{vmessLinkOnPort("number-port", 8103), "8103"},
		{strings.TrimRight(vmessLinkOnPort("unpadded", 8104), "="), "8104"},
		{"vmess://not-base64!", ""},
		{"", ""},
	} {
		if got := configPort(c.link); got != c.want {
			t.Errorf("configPort(%q) = %q, want %q", c.link, got, c.want)
		}
	}
}

// A word with a colon and digits picks the config that connects to that port: the inbound the owner knows by its port (the panel's id of an
// inbound is in no link). Names still work beside it, and the first config wins when no word fits.
func TestPickConfigByPort(t *testing.T) {
	de := "vless://u@de.example:443?type=tcp#Germany-abc"
	tr := "vless://u@tr.example:8101?type=tcp&security=tls#turkey-tcp-tls-abc"
	other := "trojan://p@h.example:8102#Other"
	nl := vmessLinkOnPort("Netherlands-abc", 8103)
	all := []string{de, tr, other, nl}

	for _, c := range []struct {
		match string
		want  string
	}{
		{":8101", tr},
		{" :8101 ", tr},
		{":8102", other},
		{":8103", nl},         // a vmess link, its port a number
		{":9999", de},         // no config on it: the first
		{"8101", de},          // no colon: a word of the name, and no name has it
		{":81o1", de},         // not a port, and no name has it
		{":", de},             // nothing after the colon
		{":123456", de},       // more than a port has
		{"turkey, :8102", tr}, // the first config that has any of the words: Turkey comes before the other
		{":8102, turkey", tr}, // the order of the words does not matter, the order of the configs does
		{"france, :8103", nl}, // a word that fits nothing is skipped
		{"،:8102،", other},    // Persian commas
	} {
		if got := pickConfig(all, c.match); got != c.want {
			t.Errorf("pickConfig(match %q) = %q, want %q", c.match, got, c.want)
		}
	}
}

package tour

import "testing"

func TestAnalyticsHTMLForPage(t *testing.T) {
	const analytics = `<script data-test="analytics"></script>`
	const cmp = `<script src="https://fundingchoicesmessages.google.com/i/pub-test?ers=1"></script><script data-test="cmp"></script>`
	const start = `<!-- tour-standalone-cmp -->`
	const end = `<!-- /tour-standalone-cmp -->`
	configured := analytics + start + cmp + end
	for _, test := range []struct {
		name, analytics, ad, want string
		invalid                   bool
	}{
		{name: "preview"},
		{name: "existing configuration", analytics: analytics, ad: "ads", want: analytics},
		{name: "no advertising", analytics: configured, want: analytics + cmp},
		{name: "native CMP", analytics: configured, ad: "ads", want: analytics},
		{name: "missing closing marker", analytics: start + cmp, invalid: true},
		{name: "reversed markers", analytics: end + cmp + start, invalid: true},
		{name: "empty marker", analytics: start + end, invalid: true},
		{name: "duplicate marker", analytics: configured + configured, invalid: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := AnalyticsHTMLForPage(test.analytics, test.ad)
			if (err != nil) != test.invalid || got != test.want {
				t.Fatalf("analytics HTML = %q, err = %v; want %q, invalid = %t", got, err, test.want, test.invalid)
			}
		})
	}
}

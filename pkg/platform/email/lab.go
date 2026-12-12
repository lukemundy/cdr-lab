package email

// LabColours are the hex colours of the lab brand (web/packages/tokens/tokens/brand/lab.json) for an email body. A test
// fails when they differ from the tokens. Each pair is a pair of text and background roles that the design system's
// contrast test checks.
type LabColours struct {
	Page, Surface, Border, Text, Heading, Muted, Link, Primary, OnPrimary string
}

var Lab = LabColours{
	Page: "#f9fafb", Surface: "#ffffff", Border: "#e2e5e9", Text: "#15181e", Heading: "#15181e", Muted: "#535862",
	Link: "#2a5fb7", Primary: "#2a5fb7", OnPrimary: "#ffffff",
}

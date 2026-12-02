package domain

// Paths of the web app that the emails link to.
const (
	VerificationPath = "/verify-email"
	SignInPath       = "/sign-in"
	ResetPath        = "/reset-password"
	NewPasswordPath  = "/new-password"
)

type Link struct {
	Text string
	URL  string
}

// Email is the content of an email. The mailer adds the password statement and the demonstration statement.
type Email struct {
	// Subject has no token and no link.
	Subject    string
	Heading    string
	Paragraphs []string
	// Lists come after the paragraph at their index in Paragraphs.
	Lists []List
	// Button is the main link of the email.
	Button Link
	// Links come after the button.
	Links []Link
}

// List is a titled list of items, for example a data cluster and its permissions.
type List struct {
	Title string
	Items []string
	// After is the index of the paragraph that comes before the list.
	After int
}

// EmailContext gives the brand name and the base URI of the links of an email. The notifications also need the
// accreditation number and the contact address of the brand.
type EmailContext struct {
	BrandName string
	// BaseURI is the base URI of the web app, with no trailing slash.
	BaseURI             string
	AccreditationNumber string
	ContactAddress      string
}

// VerificationEmail has the verification link, with the token in the fragment.
func (c EmailContext) VerificationEmail(token Token) Email {
	brand, baseURI := c.BrandName, c.BaseURI

	return Email{
		Subject: "Confirm your email address for " + brand,
		Heading: "Confirm your email address",
		Paragraphs: []string{
			"Someone signed up for " + brand + " with this email address. " +
				"To set your password and become a member, confirm your email address.",
			"The link is valid for 24 hours.",
			"If you did not sign up, you can ignore this email. We do not make a membership until you confirm.",
		},
		Button: Link{Text: "Confirm your email address", URL: baseURI + VerificationPath + "#token=" + token.Value},
	}
}

// MemberEmail goes to an address that has a member, in place of the verification email.
func (c EmailContext) MemberEmail() Email {
	brand, baseURI := c.BrandName, c.BaseURI

	return Email{
		Subject: "Someone tried to sign up for " + brand + " with your email address",
		Heading: "You already have a membership",
		Paragraphs: []string{
			"Someone tried to sign up for " + brand + " with this email address. " +
				"You already have a membership, so we did not make a new one.",
			"To use your membership, sign in. If you forgot your password, reset it.",
			"If you did not try to sign up, you can ignore this email. Your membership did not change.",
		},
		Button: Link{Text: "Sign in", URL: baseURI + SignInPath},
		Links:  []Link{{Text: "Reset your password", URL: baseURI + ResetPath}},
	}
}

// ResetEmail has the reset link, with the token in the fragment.
func (c EmailContext) ResetEmail(token Token) Email {
	return Email{
		Subject: "Reset your password for " + c.BrandName,
		Heading: "Reset your password",
		Paragraphs: []string{
			"Someone asked to reset the password of your " + c.BrandName + " membership. " +
				"To choose a new password, open the link.",
			"The link is valid for 30 minutes, and it works one time.",
			"If you did not ask for this, you can ignore this email. Your password does not change.",
		},
		Button: Link{Text: "Choose a new password", URL: c.BaseURI + NewPasswordPath + "#token=" + token.Value},
	}
}

func (c EmailContext) PasswordChangedEmail() Email {
	return Email{
		Subject: "Your " + c.BrandName + " password changed",
		Heading: "Your password changed",
		Paragraphs: []string{
			"The password of your " + c.BrandName + " membership changed. We signed you out on each device.",
			"If you did not change it, reset your password now.",
		},
		Button: Link{Text: "Reset your password", URL: c.BaseURI + ResetPath},
	}
}

// PasswordStatement is the statement of the CDS that the footer of each page and each email has.
func PasswordStatement(brand string) string {
	return brand + " never needs your bank password. Never share your bank password with anyone."
}

func DemonstrationStatement(brand string) string {
	return brand + " is a demonstration and not a real service. Give only invented details."
}

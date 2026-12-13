package domain

func SupportedScopes() []string {
	return []string{
		"openid",
		"profile",
		"cdr:registration",
		"common:customer.basic:read",
		"bank:accounts.basic:read",
		"bank:accounts.detail:read",
		"bank:transactions:read",
	}
}

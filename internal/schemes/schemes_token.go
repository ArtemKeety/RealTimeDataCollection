package schemes

type Tokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type AnswerTokens struct {
	Tokens
	ID int64 `json:"id"`
}

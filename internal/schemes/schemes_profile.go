package schemes

type CreateProfile struct {
	Login    string `json:"login"`
	Password string `json:"password"`
	Email    string `json:"email"`
	Meta     string `json:"-"`
}

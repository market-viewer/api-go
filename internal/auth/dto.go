package auth

// fields needs to be exported because c.Bind wouldnt see them otherwise

// REGISTER
type registerRequest struct {
	Username       string `json:"username" validate:"required,min=3,max=50"`
	Password       string `json:"password" validate:"required,min=5,max=256"`
	PasswordRepeat string `json:"passwordRepeat" validate:"required,eqfield=Password"`
}

type registerResponse struct {
	Message       string   `json:"message"`
	RecoveryCodes []string `json:"recoveryCodes"`
}

// LOGIN
type loginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type tokensReponse struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refreshToken"`
}

// REFRESH
type refreshRequest struct {
	RefreshToken string `json:"refreshToken" validate:"required"`
}

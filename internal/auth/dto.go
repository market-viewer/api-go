package auth

// fields needs to be exported because c.Bind wouldnt see them otherwise

// REGISTER
type registerRequest struct {
	Username       string `json:"username" validate:"username"`
	Password       string `json:"password" validate:"password"`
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

// RECOVER
type recoverRequest struct {
	Username          string `json:"username" validate:"required"`
	RecoverCode       string `json:"recoverCode" validate:"required"`
	NewPassword       string `json:"newPassword" validate:"password"`
	NewPasswordRepeat string `json:"newPasswordRepeat" validate:"required,eqfield=NewPassword"`
}

// generic message response
type messageResponse struct {
	Message string `json:"message"`
}

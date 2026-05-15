package auth

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginResponse is the JSON body; the session JWT is also set as an HTTP-only cookie.
type LoginResponse struct {
	ID    uint   `json:"id"`
	Email string `json:"email"`
}

type UserEnvelope struct {
	Data UserResponse `json:"data"`
}

type LoginEnvelope struct {
	Data LoginResponse `json:"data"`
}

type UserResponse struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type ErrorResponse struct {
	Message string `json:"message"`
}

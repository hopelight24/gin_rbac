package auth

type RegisterCompanyRequest struct {
	CompanyName     string `form:"company_name" binding:"required"`
	Phone           string `form:"phone" binding:"required"`
	Email           string `form:"email" binding:"required,email"`
	FirstName       string `form:"first_name" binding:"required"`
	LastName        string `form:"last_name" binding:"required"`
	Username        string `form:"username" binding:"required"`
	Password        string `form:"password" binding:"required,min=6"`
	ConfirmPassword string `form:"confirm_password" binding:"required,eqfield=Password"`
}

type RegisterCustomerRequest struct {
	// CompanyName     string `form:"company_name"`
	Phone           string `form:"phone" binding:"required"`
	Email           string `form:"email" binding:"required,email"`
	FirstName       string `form:"first_name" binding:"required"`
	LastName        string `form:"last_name" binding:"required"`
	Username        string `form:"username" binding:"required"`
	Password        string `form:"password" binding:"required,min=6"`
	ConfirmPassword string `form:"confirm_password" binding:"required,eqfield=Password"`
}

type LoginRequest struct {
	Email    string `form:"email" binding:"required,email"`
	Password string `form:"password" binding:"required"`
}

type ForgotPasswordRequest struct {
	Email string `form:"email" binding:"required,email"`
}

type ResetPasswordRequest struct {
	Email           string `form:"email" binding:"required,email"`
	OTP             string `form:"otp" binding:"required"`
	Password        string `form:"password" binding:"required,min=6"`
	ConfirmPassword string `form:"confirm_password" binding:"required,eqfield=Password"`
}

type VerifyOTPRequest struct {
	Email   string `form:"email" binding:"required,email"`
	OTP     string `form:"otp" binding:"required"`
	Purpose string `form:"purpose" binding:"required"`
}

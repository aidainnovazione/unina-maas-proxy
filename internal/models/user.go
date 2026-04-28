package models

type UserInfoResponse struct {
	Username           string `json:"username"`
	Email              string `json:"email"`
	Phone              string `json:"phone"`
	DisplayName        string `json:"displayName,omitempty"`
	IsPasswordSettable bool   `json:"isPasswordSettable"`
}

type UpdateProfileRequest struct {
	Username    string `json:"username"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	DisplayName string `json:"displayName,omitempty"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"oldPassword"`
	NewPassword string `json:"newPassword"`
}

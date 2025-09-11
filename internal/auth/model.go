package auth

import "time"

type UserRole string

const (
	UserRoleAdmin    UserRole = "admin"
	UserRoleCustomer UserRole = "customer"
	UserRoleMerchant UserRole = "merchant"
)

type User struct {
	ID                   string     `json:"id" db:"id"`
	CreatedAt            time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt            *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
	Email                string     `json:"email" db:"email"`
	EmailVerified        bool       `json:"email_verified" db:"email_verified"`
	EmailVerifiedAt      *time.Time `json:"email_verified_at omitempty" db:"email_verified_at"`
	PasswordHash         string     `json:"-" db:"password_hash"`
	PasswordChangedAt    *time.Time `json:"-" db:"password_changed_at"`
	FailedLogins         int        `json:"-" db:"failed_logins"`
	LockedUntil          *time.Time `json:"-" db:"locked_until"`
	Role                 UserRole   `json:"role" db:"role"`
	IsActive             bool       `json:"is_active" db:"is_active"`
	LastLoginAt          *time.Time `json:"last_login_at,omitempty" db:"last_login_at"`
	TwoFAEnabled         bool       `json:"two_fa_enabled" db:"two_fa_enabled"`
	TwoFASecretEncrypted string     `json:"-" db:"two_fa_secret_encrypted"`
	PhoneNumber          *string    `json:"phone_number,omitempty" db:"phone_number"`
	PhoneNumberVerified  bool       `json:"phone_verified" db:"phone_verified"`
	Locale               *string    `json:"locale,omitempty" db:"locale"`
	Timezone             *string    `json:"timezone,omitempty" db:"timezone"`
	AvatarUrl            *string    `json:"avatar_url,omitempty" db:"avatar_url"`
	DefaultAddressID     *string    `json:"default_address_id,omitempty" db:"default_address_id"`
	Metadata             []byte     `json:"metadata,omitempty" db:"metadata"`
}

type UserWithPassword struct {
	User
	PasswordHash string `json:"-"`
}

type RefreshToken struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	TokenHash string    `json:"-" db:"token_hash"`
	UserAgent *string   `json:"user_agent,omitempty" db:"user_agent"`
	IP        *string   `json:"ip,omitempty" db:"ip"`
	DeviceID  *string   `json:"device_id,omitempty" db:"device_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
	Revoked   bool      `json:"revoked" db:"revoked"`
}

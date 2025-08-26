package value_object

import (
	"strings"
	"testing"
)

func TestNewPassword(t *testing.T) {
	tests := []struct {
		name    string
		password string
		wantErr bool
		errMsg  string
	}{
		{
			name:     "valid password",
			password: "password123",
			wantErr:  false,
		},
		{
			name:     "valid complex password",
			password: "MySecureP@ssw0rd!",
			wantErr:  false,
		},
		{
			name:     "minimum length password",
			password: "passwor1",
			wantErr:  false,
		},
		{
			name:     "too short password",
			password: "pass123",
			wantErr:  true,
			errMsg:   "password must be at least 8 characters long",
		},
		{
			name:     "empty password",
			password: "",
			wantErr:  true,
			errMsg:   "password must be at least 8 characters long",
		},
		{
			name:     "whitespace password",
			password: "   ",
			wantErr:  true,
			errMsg:   "password must be at least 8 characters long",
		},
		{
			name:     "password without letters",
			password: "12345678",
			wantErr:  true,
			errMsg:   "password must contain at least one letter",
		},
		{
			name:     "password with only symbols",
			password: "!@#$%^&*",
			wantErr:  true,
			errMsg:   "password must contain at least one letter",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			password, err := NewPassword(tt.password)
			
			if tt.wantErr {
				if err == nil {
					t.Errorf("NewPassword() error = nil, wantErr %v", tt.wantErr)
					return
				}
				if tt.errMsg != "" && err.Error() != tt.errMsg {
					t.Errorf("NewPassword() error message = %v, want %v", err.Error(), tt.errMsg)
				}
				return
			}
			
			if err != nil {
				t.Errorf("NewPassword() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			
			if password == nil {
				t.Error("NewPassword() returned nil password")
				return
			}
			
			// 验证密码值被正确存储（去除前后空格）
			expected := strings.TrimSpace(tt.password)
			if password.Value() != expected {
				t.Errorf("NewPassword() password.Value() = %v, want %v", password.Value(), expected)
			}
		})
	}
}

func TestPassword_Value(t *testing.T) {
	password, err := NewPassword("mypassword123")
	if err != nil {
		t.Fatalf("NewPassword() error = %v", err)
	}
	
	if got := password.Value(); got != "mypassword123" {
		t.Errorf("Password.Value() = %v, want %v", got, "mypassword123")
	}
}

func TestPassword_String(t *testing.T) {
	password, err := NewPassword("mypassword123")
	if err != nil {
		t.Fatalf("NewPassword() error = %v", err)
	}
	
	// 出于安全考虑，String() 不应该返回实际密码
	if got := password.String(); got != "****" {
		t.Errorf("Password.String() = %v, want %v", got, "****")
	}
}

func TestPassword_MaxLength(t *testing.T) {
	// 创建一个129字符的密码
	longPassword := strings.Repeat("a", 129)
	
	_, err := NewPassword(longPassword)
	if err == nil {
		t.Error("NewPassword() should return error for password longer than 128 characters")
	}
	
	expectedErr := "password must be less than 128 characters long"
	if err.Error() != expectedErr {
		t.Errorf("NewPassword() error = %v, want %v", err.Error(), expectedErr)
	}
}

func TestPassword_TrimSpaces(t *testing.T) {
	password, err := NewPassword("  password123  ")
	if err != nil {
		t.Fatalf("NewPassword() error = %v", err)
	}
	
	if password.Value() != "password123" {
		t.Errorf("Password should trim spaces, got %v", password.Value())
	}
}
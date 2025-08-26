package value_object

import (
	"strings"
	"testing"
)

func TestNewEmail(t *testing.T) {
	tests := []struct {
		name    string
		email   string
		wantErr bool
	}{
		{
			name:    "valid email",
			email:   "test@example.com",
			wantErr: false,
		},
		{
			name:    "valid email with uppercase",
			email:   "TEST@EXAMPLE.COM",
			wantErr: false,
		},
		{
			name:    "valid email with numbers",
			email:   "user123@domain123.com",
			wantErr: false,
		},
		{
			name:    "empty email",
			email:   "",
			wantErr: true,
		},
		{
			name:    "whitespace email",
			email:   "   ",
			wantErr: true,
		},
		{
			name:    "invalid format - no @",
			email:   "testexample.com",
			wantErr: true,
		},
		{
			name:    "invalid format - no domain",
			email:   "test@",
			wantErr: true,
		},
		{
			name:    "invalid format - no user",
			email:   "@example.com",
			wantErr: true,
		},
		{
			name:    "invalid format - no TLD",
			email:   "test@example",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			email, err := NewEmail(tt.email)
			
			if tt.wantErr {
				if err == nil {
					t.Errorf("NewEmail() error = nil, wantErr %v", tt.wantErr)
				}
				return
			}
			
			if err != nil {
				t.Errorf("NewEmail() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			
			if email == nil {
				t.Error("NewEmail() returned nil email")
				return
			}
			
			// 验证邮箱被转换为小写
			expected := strings.ToLower(strings.TrimSpace(tt.email))
			if email.Value() != expected {
				t.Errorf("NewEmail() email.Value() = %v, want %v", email.Value(), expected)
			}
		})
	}
}

func TestEmail_Value(t *testing.T) {
	email, err := NewEmail("test@example.com")
	if err != nil {
		t.Fatalf("NewEmail() error = %v", err)
	}
	
	if got := email.Value(); got != "test@example.com" {
		t.Errorf("Email.Value() = %v, want %v", got, "test@example.com")
	}
}

func TestEmail_String(t *testing.T) {
	email, err := NewEmail("test@example.com")
	if err != nil {
		t.Fatalf("NewEmail() error = %v", err)
	}
	
	if got := email.String(); got != "test@example.com" {
		t.Errorf("Email.String() = %v, want %v", got, "test@example.com")
	}
}

func TestEmail_Equals(t *testing.T) {
	email1, _ := NewEmail("test@example.com")
	email2, _ := NewEmail("test@example.com")
	email3, _ := NewEmail("other@example.com")
	
	tests := []struct {
		name   string
		email1 *Email
		email2 *Email
		want   bool
	}{
		{
			name:   "same emails",
			email1: email1,
			email2: email2,
			want:   true,
		},
		{
			name:   "different emails",
			email1: email1,
			email2: email3,
			want:   false,
		},
		{
			name:   "nil email",
			email1: email1,
			email2: nil,
			want:   false,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.email1.Equals(tt.email2); got != tt.want {
				t.Errorf("Email.Equals() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEmail_CaseInsensitive(t *testing.T) {
	email1, err := NewEmail("TEST@EXAMPLE.COM")
	if err != nil {
		t.Fatalf("NewEmail() error = %v", err)
	}
	
	email2, err := NewEmail("test@example.com")
	if err != nil {
		t.Fatalf("NewEmail() error = %v", err)
	}
	
	if !email1.Equals(email2) {
		t.Error("Emails should be equal regardless of case")
	}
	
	if email1.Value() != "test@example.com" {
		t.Errorf("Email should be converted to lowercase, got %v", email1.Value())
	}
}
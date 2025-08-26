package value_object

import (
	"strings"
	"testing"
)

func TestNewRole(t *testing.T) {
	tests := []struct {
		name    string
		role    string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid company role",
			role:    "company",
			wantErr: false,
		},
		{
			name:    "valid jobseeker role",
			role:    "jobseeker",
			wantErr: false,
		},
		{
			name:    "valid admin role",
			role:    "admin",
			wantErr: false,
		},
		{
			name:    "uppercase company role",
			role:    "COMPANY",
			wantErr: false,
		},
		{
			name:    "mixed case jobseeker role",
			role:    "JobSeeker",
			wantErr: false,
		},
		{
			name:    "empty role",
			role:    "",
			wantErr: true,
			errMsg:  "role cannot be empty",
		},
		{
			name:    "whitespace role",
			role:    "   ",
			wantErr: true,
			errMsg:  "role cannot be empty",
		},
		{
			name:    "invalid role",
			role:    "manager",
			wantErr: true,
			errMsg:  "invalid role: must be company, jobseeker, or admin",
		},
		{
			name:    "invalid role with special chars",
			role:    "user@123",
			wantErr: true,
			errMsg:  "invalid role: must be company, jobseeker, or admin",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			role, err := NewRole(tt.role)
			
			if tt.wantErr {
				if err == nil {
					t.Errorf("NewRole() error = nil, wantErr %v", tt.wantErr)
					return
				}
				if tt.errMsg != "" && err.Error() != tt.errMsg {
					t.Errorf("NewRole() error message = %v, want %v", err.Error(), tt.errMsg)
				}
				return
			}
			
			if err != nil {
				t.Errorf("NewRole() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			
			if role == nil {
				t.Error("NewRole() returned nil role")
				return
			}
			
			// 验证角色被转换为小写
			expected := strings.ToLower(strings.TrimSpace(tt.role))
			if role.Value() != expected {
				t.Errorf("NewRole() role.Value() = %v, want %v", role.Value(), expected)
			}
		})
	}
}

func TestRole_Value(t *testing.T) {
	role, err := NewRole("company")
	if err != nil {
		t.Fatalf("NewRole() error = %v", err)
	}
	
	if got := role.Value(); got != "company" {
		t.Errorf("Role.Value() = %v, want %v", got, "company")
	}
}

func TestRole_String(t *testing.T) {
	role, err := NewRole("jobseeker")
	if err != nil {
		t.Fatalf("NewRole() error = %v", err)
	}
	
	if got := role.String(); got != "jobseeker" {
		t.Errorf("Role.String() = %v, want %v", got, "jobseeker")
	}
}

func TestRole_Equals(t *testing.T) {
	role1, _ := NewRole("company")
	role2, _ := NewRole("company")
	role3, _ := NewRole("jobseeker")
	
	tests := []struct {
		name  string
		role1 *Role
		role2 *Role
		want  bool
	}{
		{
			name:  "same roles",
			role1: role1,
			role2: role2,
			want:  true,
		},
		{
			name:  "different roles",
			role1: role1,
			role2: role3,
			want:  false,
		},
		{
			name:  "nil role",
			role1: role1,
			role2: nil,
			want:  false,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.role1.Equals(tt.role2); got != tt.want {
				t.Errorf("Role.Equals() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRole_IsCompany(t *testing.T) {
	companyRole, _ := NewRole("company")
	jobseekerRole, _ := NewRole("jobseeker")
	
	if !companyRole.IsCompany() {
		t.Error("Company role should return true for IsCompany()")
	}
	
	if jobseekerRole.IsCompany() {
		t.Error("Jobseeker role should return false for IsCompany()")
	}
}

func TestRole_IsJobseeker(t *testing.T) {
	companyRole, _ := NewRole("company")
	jobseekerRole, _ := NewRole("jobseeker")
	
	if companyRole.IsJobseeker() {
		t.Error("Company role should return false for IsJobseeker()")
	}
	
	if !jobseekerRole.IsJobseeker() {
		t.Error("Jobseeker role should return true for IsJobseeker()")
	}
}

func TestRole_IsAdmin(t *testing.T) {
	companyRole, _ := NewRole("company")
	adminRole, _ := NewRole("admin")
	
	if companyRole.IsAdmin() {
		t.Error("Company role should return false for IsAdmin()")
	}
	
	if !adminRole.IsAdmin() {
		t.Error("Admin role should return true for IsAdmin()")
	}
}

func TestGetValidRoles(t *testing.T) {
	validRoles := GetValidRoles()
	
	if len(validRoles) != 3 {
		t.Errorf("GetValidRoles() should return 3 roles, got %d", len(validRoles))
	}
	
	expectedRoles := map[string]bool{
		"company":   true,
		"jobseeker": true,
		"admin":     true,
	}
	
	for _, role := range validRoles {
		if !expectedRoles[role] {
			t.Errorf("GetValidRoles() contains unexpected role: %v", role)
		}
	}
}
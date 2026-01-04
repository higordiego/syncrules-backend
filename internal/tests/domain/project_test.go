package domain

import (
	"testing"
)

func TestPermissionType_IsValid(t *testing.T) {
	tests := []struct {
		name string
		p    PermissionType
		want bool
	}{
		{
			name: "read permission",
			p:    PermissionTypeRead,
			want: true,
		},
		{
			name: "write permission",
			p:    PermissionTypeWrite,
			want: true,
		},
		{
			name: "admin permission",
			p:    PermissionTypeAdmin,
			want: true,
		},
		{
			name: "none permission",
			p:    PermissionTypeNone,
			want: true,
		},
		{
			name: "invalid permission",
			p:    PermissionType("invalid"),
			want: false,
		},
		{
			name: "empty permission",
			p:    PermissionType(""),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.p.IsValid(); got != tt.want {
				t.Errorf("PermissionType.IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGenerateProjectSlug(t *testing.T) {
	tests := []struct {
		name string
		arg  string
		want string
	}{
		{
			name: "simple name",
			arg:  "My Project",
			want: "my-project",
		},
		{
			name: "name with numbers",
			arg:  "Project 123",
			want: "project-123",
		},
		{
			name: "name with special chars",
			arg:  "My@Project#2024",
			want: "myproject2024",
		},
		{
			name: "all uppercase",
			arg:  "MY PROJECT",
			want: "my-project",
		},
		{
			name: "mixed case with numbers",
			arg:  "Test Project 1",
			want: "test-project-1",
		},
		{
			name: "empty string",
			arg:  "",
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GenerateProjectSlug(tt.arg); got != tt.want {
				t.Errorf("GenerateProjectSlug() = %v, want %v", got, tt.want)
			}
		})
	}
}

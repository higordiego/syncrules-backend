package domain

import (
	"testing"

	"github.com/google/uuid"
)

func TestFolder_IsAccountLevel(t *testing.T) {
	tests := []struct {
		name   string
		folder *Folder
		want   bool
	}{
		{
			name: "account level folder",
			folder: &Folder{
				AccountID: func() *uuid.UUID { id := uuid.New(); return &id }(),
				ProjectID: nil,
			},
			want: true,
		},
		{
			name: "project level folder",
			folder: &Folder{
				AccountID: func() *uuid.UUID { id := uuid.New(); return &id }(),
				ProjectID: func() *uuid.UUID { id := uuid.New(); return &id }(),
			},
			want: false,
		},
		{
			name: "folder with no account or project",
			folder: &Folder{
				AccountID: nil,
				ProjectID: nil,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.folder.IsAccountLevel(); got != tt.want {
				t.Errorf("Folder.IsAccountLevel() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFolder_IsProjectLevel(t *testing.T) {
	tests := []struct {
		name   string
		folder *Folder
		want   bool
	}{
		{
			name: "project level folder",
			folder: &Folder{
				ProjectID: func() *uuid.UUID { id := uuid.New(); return &id }(),
			},
			want: true,
		},
		{
			name: "account level folder",
			folder: &Folder{
				AccountID: func() *uuid.UUID { id := uuid.New(); return &id }(),
				ProjectID: nil,
			},
			want: false,
		},
		{
			name: "folder with no project",
			folder: &Folder{
				ProjectID: nil,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.folder.IsProjectLevel(); got != tt.want {
				t.Errorf("Folder.IsProjectLevel() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFolder_IsSynced(t *testing.T) {
	tests := []struct {
		name   string
		folder *Folder
		want   bool
	}{
		{
			name: "synced folder",
			folder: &Folder{
				SyncStatus: SyncStatusSynced,
			},
			want: true,
		},
		{
			name: "detached folder",
			folder: &Folder{
				SyncStatus: SyncStatusDetached,
			},
			want: false,
		},
		{
			name: "local folder",
			folder: &Folder{
				SyncStatus: SyncStatusLocal,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.folder.IsSynced(); got != tt.want {
				t.Errorf("Folder.IsSynced() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFolder_IsDetached(t *testing.T) {
	tests := []struct {
		name   string
		folder *Folder
		want   bool
	}{
		{
			name: "detached folder",
			folder: &Folder{
				SyncStatus: SyncStatusDetached,
			},
			want: true,
		},
		{
			name: "synced folder",
			folder: &Folder{
				SyncStatus: SyncStatusSynced,
			},
			want: false,
		},
		{
			name: "local folder",
			folder: &Folder{
				SyncStatus: SyncStatusLocal,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.folder.IsDetached(); got != tt.want {
				t.Errorf("Folder.IsDetached() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFolder_IsLocal(t *testing.T) {
	tests := []struct {
		name   string
		folder *Folder
		want   bool
	}{
		{
			name: "local folder",
			folder: &Folder{
				SyncStatus: SyncStatusLocal,
			},
			want: true,
		},
		{
			name: "synced folder",
			folder: &Folder{
				SyncStatus: SyncStatusSynced,
			},
			want: false,
		},
		{
			name: "detached folder",
			folder: &Folder{
				SyncStatus: SyncStatusDetached,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.folder.IsLocal(); got != tt.want {
				t.Errorf("Folder.IsLocal() = %v, want %v", got, tt.want)
			}
		})
	}
}

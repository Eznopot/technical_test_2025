package algo

import (
	"reflect"
	"testing"
)

func TestFindShortestPath(t *testing.T) {
	tests := []struct {
		name        string
		users       []UserNode
		startUserID uint
		endUserID   uint
		want        []uint
	}{
		{
			name: "Same user (start == end)",
			users: []UserNode{
				{UserID: 1, GroupIDs: []uint{10}},
			},
			startUserID: 1,
			endUserID:   1,
			want:        []uint{1},
		},
		{
			name: "Direct connection (same group)",
			users: []UserNode{
				{UserID: 1, GroupIDs: []uint{10}},
				{UserID: 2, GroupIDs: []uint{10}},
			},
			startUserID: 1,
			endUserID:   2,
			want:        []uint{1, 2},
		},
		{
			name: "Chain connection (1 -> 2 -> 3)",
			users: []UserNode{
				{UserID: 1, GroupIDs: []uint{10}},
				{UserID: 2, GroupIDs: []uint{10, 20}},
				{UserID: 3, GroupIDs: []uint{20}},
			},
			startUserID: 1,
			endUserID:   3,
			want:        []uint{1, 2, 3},
		},
		{
			name: "No connection between users",
			users: []UserNode{
				{UserID: 1, GroupIDs: []uint{10}},
				{UserID: 2, GroupIDs: []uint{20}},
			},
			startUserID: 1,
			endUserID:   2,
			want:        nil,
		},
		{
			name: "Choose shortest path when multiple exist",
			users: []UserNode{
				{UserID: 1, GroupIDs: []uint{10}},
				{UserID: 2, GroupIDs: []uint{10, 20}},
				{UserID: 3, GroupIDs: []uint{20, 30}},
				{UserID: 4, GroupIDs: []uint{30}},
				{UserID: 5, GroupIDs: []uint{10, 30}},
			},
			startUserID: 1,
			endUserID:   4,
			want:        []uint{1, 5, 4}, // 1 -> 5 -> 4 is shorter than 1 -> 2 -> 3 -> 4
		},
		{
			name: "User not found",
			users: []UserNode{
				{UserID: 1, GroupIDs: []uint{10}},
			},
			startUserID: 1,
			endUserID:   99,
			want:        nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FindShortestPath(tt.users, tt.startUserID, tt.endUserID)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("FindShortestPath() = %v, want %v", got, tt.want)
			}
		})
	}
}

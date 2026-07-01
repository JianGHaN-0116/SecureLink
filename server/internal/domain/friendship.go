package domain

import (
	"time"

	"github.com/google/uuid"
)

// Friendship 好友关系
type Friendship struct {
	ID        uuid.UUID  `json:"id" db:"id"`
	UserID    uuid.UUID  `json:"user_id" db:"user_id"`
	FriendID  uuid.UUID  `json:"friend_id" db:"friend_id"`
	Status    string     `json:"status" db:"status"` // pending, accepted, blocked
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
}

// FriendshipStatus 好友关系状态
type FriendshipStatus string

const (
	FriendshipPending  FriendshipStatus = "pending"
	FriendshipAccepted FriendshipStatus = "accepted"
	FriendshipBlocked  FriendshipStatus = "blocked"
)

// Group 群组
type Group struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	OwnerID     uuid.UUID `json:"owner_id" db:"owner_id"`
	Description string    `json:"description" db:"description"`
	AvatarURL   string    `json:"avatar_url" db:"avatar_url"`
	MaxMembers  int       `json:"max_members" db:"max_members"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// GroupMember 群组成员
type GroupMember struct {
	ID        uuid.UUID `json:"id" db:"id"`
	GroupID   uuid.UUID `json:"group_id" db:"group_id"`
	UserID    uuid.UUID `json:"user_id" db:"user_id"`
	Role      string    `json:"role" db:"role"` // owner, admin, member
	JoinedAt  time.Time `json:"joined_at" db:"joined_at"`
}

// GroupRole 群组角色
type GroupRole string

const (
	GroupOwner  GroupRole = "owner"
	GroupAdmin  GroupRole = "admin"
	GroupMemberRole GroupRole = "member"
)

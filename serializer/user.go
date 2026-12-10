package serializer

import "singo/model"

// User is the user serializer.
type User struct {
	ID        uint   `json:"id"`
	UserName  string `json:"user_name"`
	Nickname  string `json:"nickname"`
	Status    string `json:"status"`
	Avatar    string `json:"avatar"`
	CreatedAt int64  `json:"created_at"`
}

// BuildUser serializes a user.
func BuildUser(user model.User) User {
	return User{
		ID:        user.ID,
		UserName:  user.UserName,
		Nickname:  user.Nickname,
		Status:    user.Status,
		Avatar:    user.Avatar,
		CreatedAt: user.CreatedAt.Unix(),
	}
}

// BuildUserResponse serializes a user response.
func BuildUserResponse(user model.User) Response {
	return Response{
		Data: BuildUser(user),
	}
}

// UserList is the paginated user list payload.
type UserList struct {
	Users      []User     `json:"users"`
	Pagination Pagination `json:"pagination"`
}

// BuildUserListResponse serializes a paginated user list response.
func BuildUserListResponse(users []model.User, pagination Pagination) Response {
	list := UserList{
		Users:      make([]User, 0, len(users)),
		Pagination: pagination,
	}
	for _, user := range users {
		list.Users = append(list.Users, BuildUser(user))
	}
	return Response{Data: list}
}

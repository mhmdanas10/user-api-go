package user

var userStore = UsersProtected{users: make(map[int]User)}

var userService = UserService{store: &userStore}

func GetUserSerivce() UserService {
	return userService
}

package user

import (
	"cmp"
	"log"
	"slices"
	"sync"
)

type User struct {
	Name string `json:"name"`
	ID   int    `json:"id"`
}

type CreateUserRequest struct {
	Name string `json:"name"`
}

type UsersProtected struct {
	mu     sync.RWMutex
	users  map[int]User
	nextID int
}

type UserService struct {
	store *UsersProtected
}

func (userService *UserService) GetAllUsers() []User {
	userService.store.mu.RLock()

	usersCopy := make([]User, 0, len(userService.store.users))

	for _, v := range userService.store.users {
		usersCopy = append(usersCopy, v)
	}

	userService.store.mu.RUnlock()

	sortedUsers := slices.SortedFunc(slices.Values(usersCopy), func(a, b User) int { return cmp.Compare(a.ID, b.ID) })
	return sortedUsers
}

func (userService *UserService) CreateUser(name string) User {
	userService.store.mu.Lock()
	defer userService.store.mu.Unlock()
	userService.store.nextID++
	newUser := User{Name: name, ID: userService.store.nextID}

	userService.store.users[userService.store.nextID] = newUser
	return newUser
}

func (userService *UserService) GetUser(id int) (User, bool) {
	userService.store.mu.RLock()
	defer userService.store.mu.RUnlock()

	u, exists := userService.store.users[id]
	if !exists {
		return User{}, false
	}

	return u, true
}

func (userService *UserService) DeleteUser(id int) bool {
	userService.store.mu.Lock()
	defer userService.store.mu.Unlock()
	_, exists := userService.store.users[id]

	if !exists {
		return false
	}

	log.Printf("User with id: %v is deleted", userService.store.users[id].ID)
	delete(userService.store.users, id)
	return true
}

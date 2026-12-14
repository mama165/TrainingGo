package main

import (
	"fmt"
	"slices"
	"strings"
	"uuid"
)

func main() {

}

func hasDuplicates(ids []int64) bool {
	m := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if _, ok := m[id]; !ok {
			m[id] = struct{}{}
			continue
		}
		return true
	}
	return false
}

func countOccurrences(values []string) map[string]int64 {
	m := make(map[string]int64)
	for _, v := range values {
		m[v]++
	}
	return m
}

func isPalindrome(word string) bool {
	sanitizedWord := strings.TrimSpace(word)
	letters := []rune(sanitizedWord)
	for i := range letters {
		if i+1 >= len(letters)-i {
			return true
		}
		if letters[i] != letters[len(letters)-1-i] {
			return false
		}
	}
	return true
}

// find indexes i,j where target = values[i]+values[j]
// i can't be equal to j
// Return false if no result
// First match only
// Positive and negative integers
func twoSum(integers []int64, target int64) ([]int, bool) {
	if len(integers) == 0 {
		return nil, false
	}
	m := make(map[int64]int)
	for j, v := range integers {
		if i, ok := m[v]; ok {
			return []int{i, j}, true
		}
		remaining := target - v
		m[remaining] = j
	}
	return nil, false
}

type User struct {
	id   uuid.UUID
	name string
}
type ErrUserAlreadyExists struct {
	id uuid.UUID
}

type ErrUuidSyntax struct {
	id string
}

type ErrUserNotFound struct {
	id uuid.UUID
}

func (e ErrUserAlreadyExists) Error() string {
	return fmt.Sprintf("user %s already exists", e.id)
}

func (e ErrUserNotFound) Error() string {
	return fmt.Sprintf("user %s not found", e.id)
}

func (e ErrUuidSyntax) Error() string {
	return fmt.Sprintf("user id %s is invalid", e.id)
}

type UserService struct {
	m     map[uuid.UUID]int
	users []User
}

func NewUserService() *UserService {
	return &UserService{
		m:     make(map[uuid.UUID]int, 10000),
		users: make([]User, 0, 10000),
	}
}

func (userService *UserService) register(id, name string) error {
	userID, err := uuid.Parse(id)
	if err != nil {
		return ErrUuidSyntax{id: id}
	}
	if _, ok := userService.m[userID]; ok {
		return ErrUserAlreadyExists{id: userID}
	}

	userService.users = append(userService.users, User{id: userID, name: name})
	userService.m[userID] = len(userService.users) - 1 // index of user in slice
	return nil
}

func (userService *UserService) findUserById(id string) (*User, error) {
	userID, err := uuid.Parse(id)
	if err != nil {
		return nil, ErrUuidSyntax{id: id}
	}
	index, ok := userService.m[userID]
	if !ok {
		return nil, nil
	}
	if 0 <= index && index < len(userService.users) {
		u := userService.users[index]
		return &u, nil
	}
	return nil, nil
}

func (userService *UserService) updateUser(id, name string) error {
	userID, err := uuid.Parse(id)
	if err != nil {
		return ErrUuidSyntax{id: id}
	}
	index, ok := userService.m[userID]
	if !ok {
		return ErrUserNotFound{id: userID}
	}
	userService.users[index] = User{id: userID, name: name}
	return nil
}

func (userService *UserService) findAllUsers() []User {
	return slices.Clone(userService.users)
}

func (userService *UserService) countUsers() int64 {
	return int64(len(userService.users))
}

func (userService *UserService) deleteUserById(id string) error {
	userID, err := uuid.Parse(id)
	if err != nil {
		return ErrUuidSyntax{id: id}
	}
	index, ok := userService.m[userID]
	if !ok {
		return ErrUserNotFound{id: userID}
	}
	before := userService.users[:index]
	after := userService.users[index+1:]
	userService.users = slices.Concat(before, after)
	delete(userService.m, userID)

	for i := len(before); i < len(userService.users); i++ {
		userService.m[userService.users[i].id] = i
	}

	return nil
}

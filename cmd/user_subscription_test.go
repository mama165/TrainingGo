package main

import (
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"
)

func Test_Register_User_Already_Exists(t *testing.T) {
	ass := require.New(t)
	userService := NewUserService()

	userID := newUUID()
	err := userService.register(userID, "Basile")
	ass.NoError(err)

	err = userService.register(userID, "Hugo")
	var e ErrUserAlreadyExists
	ass.ErrorAs(err, &e)
	ass.Equal(userID, e.id.String())
}
func Test_Register_And_Find_User(t *testing.T) {
	ass := require.New(t)
	userService := NewUserService()
	userID := newUUID()

	foundUser, err := userService.findUserById(newUUID())
	ass.NoError(err)
	ass.Nil(foundUser)

	err = userService.register(userID, "Basile")
	ass.NoError(err)

	maybeUser, err := userService.findUserById(userID)
	ass.NoError(err)
	ass.NotNil(maybeUser)
	ass.Equal(userID, maybeUser.id.String())
	ass.Equal("Basile", maybeUser.name)
}

func Test_Find_User_By_Id_When_No_User_Found(t *testing.T) {
	ass := require.New(t)
	userService := NewUserService()
	userID := newUUID()

	err := userService.register(userID, "Basile")
	ass.NoError(err)

	maybeUser, err := userService.findUserById("849ea884-2957-4435-a246-6b4520b09721")
	ass.NoError(err)
	ass.Nil(maybeUser)
}

func Test_Update_User_Not_Found(t *testing.T) {
	ass := require.New(t)
	userService := NewUserService()
	userID := newUUID()

	err := userService.register(userID, "Basile")
	ass.NoError(err)

	uuidNewUser := newUUID()
	err = userService.updateUser(uuidNewUser, "Alan")
	ass.Error(err)
	var e ErrUserNotFound
	ass.ErrorAs(err, &e)
	ass.Equal(uuid.MustParse(uuidNewUser), e.id)
}

func Test_Update_User(t *testing.T) {
	ass := require.New(t)
	userService := NewUserService()

	// Given 3 users
	user1 := User{id: uuid.New(), name: "Basile"}
	user2 := User{id: uuid.New(), name: "Léo"}
	user3 := User{id: uuid.New(), name: "Flavien"}
	// And user2 after update
	userToUpdate := User{id: user2.id, name: "Alan"}

	// And registering users
	err := userService.register(user1.id.String(), user1.name)
	ass.NoError(err)
	err = userService.register(user2.id.String(), user2.name)
	ass.NoError(err)
	err = userService.register(user3.id.String(), user3.name)
	ass.NoError(err)

	// When updating user2
	err = userService.updateUser(user2.id.String(), "Alan")
	ass.NoError(err)

	// Then order has not changed
	allUsers := userService.findAllUsers()
	expected := []User{user1, userToUpdate, user3}
	ass.Equal(expected, allUsers)
}

func Test_Count_User(t *testing.T) {
	ass := require.New(t)
	userService := NewUserService()

	ass.Zero(userService.countUsers())

	err := userService.register(newUUID(), "Olivier")
	ass.NoError(err)

	initialCountUsers := userService.countUsers()
	ass.Equal(int64(1), initialCountUsers)
}

func newUUID() string {
	return uuid.New().String()
}

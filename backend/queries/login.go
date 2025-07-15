package queries

import (
	"fmt"
	"forum/data"
	"forum/data/dto"
)

func LogIn(loginDTO dto.LoginDTO) (session data.Session, err error) {
	userExists, err := UserExistsByEmail(loginDTO.Email)
	if err != nil {
		return session, err
	}
	if !userExists {
		err = fmt.Errorf("user with email %s does not exist", loginDTO.Email)
		return session, err
	}

	checkUser, err := GetUserByEmail(loginDTO.Email)
	if err != nil {
		return session, err
	}

	user, err := checkUserPassword(checkUser.Username, loginDTO.Password)
	if err != nil {
		return session, err
	}

	session = GenerateNewSession(user.ID)
	err = nil

	return
}

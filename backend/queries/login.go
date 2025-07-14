package queries

import (
	"fmt"
	"forum/data"
	"forum/data/dto"
)

func LogIn(loginDTO dto.LoginDTO) (session data.Session, err error) {
	userExists, err := UserExistsByName(loginDTO.Username)
	if err != nil {
		return session, err
	}
	if !userExists {
		err = fmt.Errorf("user %s does not exist", loginDTO.Username)
		return session, err
	}

	user, err := checkUserPassword(loginDTO.Username, loginDTO.Password)
	if err != nil {
		return session, err
	}

	session = GenerateNewSession(user.ID)
	err = nil

	return
}

package auth
import (
	//"log"
	"github.com/alexedwards/argon2id"
	//"github.com/fatih/color"
)

func CheckPasswordHash(password, hash string) (bool, error) {
	match, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		//log.Printf(color.RedString("ERROR -- Issue comparing hash and password: %v", err))
		return false, err
	}
	if match {
		//log.Print(color.YellowString("AUTHENTICATION -- Password match sucessful"))
		return true, nil
	}
	//log.Print(color.YellowString("AUTHENTICATION -- Password match failed"))
	return false, nil
}
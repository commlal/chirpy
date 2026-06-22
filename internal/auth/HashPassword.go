package auth
import (
	//"log"
	"github.com/alexedwards/argon2id"
	//"github.com/fatih/color"
)


func HashPassword(password string) (string, error) {
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		//log.Printf(color.RedString("ERROR -- Issue hashing user password: %v", err))
		return "", err
	}
	//log.Print(color.YellowString("AUTHENTICATION -- Password hashed sucessfully"))
	return string(hash), nil
}
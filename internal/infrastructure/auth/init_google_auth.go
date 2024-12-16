package auth

import (
	"github.com/cnc-csku/recruiting-web-backend/configs"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

var (
	GoogleOauthConfig *oauth2.Config
	GoogleOauthState  = "randomstate" // Use a secure random string in production
)

func InitGoogleAuth(config *configs.Config) {
	GoogleOauthConfig = &oauth2.Config{
		ClientID:     config.GoogleClientID,
		ClientSecret: config.GoogleClientSecret,
		RedirectURL:  config.RedirectURL,
		Scopes:       []string{"https://www.googleapis.com/auth/userinfo.email", " https://www.googleapis.com/auth/userinfo.profile"},
		Endpoint:     google.Endpoint,
	}
}

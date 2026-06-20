package cmd

// Me represents the user information from the /me endpoint
type Me struct {
	Country     string
	DisplayName string
	Email       string
	Product     string
	ProfileURL  string
}

func fetchMe() (Me, error) {
	return Client.GetMe()
}

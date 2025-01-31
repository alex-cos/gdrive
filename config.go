package main

// OAuth2Config : OAuth2 config from config file.
type OAuth2Config struct {
	ClientID     string `toml:"client_id"`
	ClientSecret string `toml:"client_secret"`
}

// Config : Info from config file.
type Config struct {
	OAuth2 OAuth2Config `toml:"OAuth2"`
}

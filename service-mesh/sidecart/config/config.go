package config

func LoadConfig() *ApplicationConfig {
	applicationConfig, err := LoadApplicationConfig()
	if err != nil {
		panic(err)
	}

	return applicationConfig
}

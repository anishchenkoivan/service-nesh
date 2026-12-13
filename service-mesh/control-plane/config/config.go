package config

func LoadConfig() (applicationConfig *ApplicationConfig, controlPlaneConfig *ControlPlaneConfig) {
	applicationConfig, err := LoadApplicationConfig()
	if err != nil {
		panic(err)
	}

	controlPlaneConfig, err = LoadControlPlaneConfig(applicationConfig.ControlPlaneConfigPath)
	if err != nil {
		panic(err)
	}

	return
}

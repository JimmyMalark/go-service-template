package config

type Config struct {
	Server  ServerConfig  `yaml:"server"`
	Logging LoggingConfig `yaml:"logging"`
	Storage StorageConfig `yaml:"storage"`
}

type ServerConfig struct {
	Host string `yaml:"host" env:"go-service-template_SERVER_HOST"`
	Port int    `yaml:"port" env:"go-service-template_SERVER_PORT"`
}

type LoggingConfig struct {
	Level string `yaml:"level" env:"go-service-template_LOG_LEVEL"`
}

type StorageConfig struct {
	Driver string `yaml:"driver" env:"go-service-template_STORAGE_DRIVER"`
	Path   string `yaml:"path" env:"go-service-template_STORAGE_PATH"`
}

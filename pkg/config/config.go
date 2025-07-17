package config

import "flag"

type Config interface {
	// Server
	ServerAddress() string
	Env() string
	// Database
	PostgreSQLUser() string
	PostgreSQLPassword() string
	PostgreSQLName() string
	PostgreSQLHost() string
	PostgreSQLPort() int
	PostgreSQLSSLMode() string
	MigrationsAction() string
	// Image Storage
	ImageStoragePath() string
	MaxImageSize() int64
	AllowedImageTypes() []string
}

type config struct {
	serverAddrs string
	environment string
	// DBs
	postgreSQLUser     string
	postgreSQLPassword string
	postgreSQLName     string
	postgreSQLHost     string
	postgreSQLPort     int
	postgreSQLSSLMode  string
	migrationsAction   string
	// Image Storage
	imageStoragePath  string
	maxImageSize      int64
	allowedImageTypes []string
}

func LoadConfigFlags() Config {
	serverAddrs := flag.String("address", ":8080", "Server address port")
	environment := flag.String("environment", "development", "Server environment")

	// Databases
	postgreSQLUser := flag.String("db_user", "calart_user", "PostgreSQL database user")
	postgreSQLPassword := flag.String("db_pass", "calart_password", "PostgreSQL database password")
	postgreSQLName := flag.String("db_name", "calart", "PostgreSQL database name")
	postgreSQLHost := flag.String("db_host", "localhost", "PostgreSQL database host")
	postgreSQLPort := flag.Int("db_port", 5432, "PostgreSQL database port")
	postgreSQLSSLMode := flag.String("db_ssl_mode", "disable", "PostgreSQL database SSL mode")
	migrationsAction := flag.String("migrations_action", "migrate", "Driver action to be performed: migrate-rollback")

	// Image Storage
	imageStoragePath := flag.String("image_storage_path", "./media", "Path to store uploaded images")
	maxImageSize := flag.Int64("max_image_size", 10*1024*1024, "Maximum image size in bytes (default: 10MB)")

	flag.Parse()
	return &config{
		serverAddrs:        *serverAddrs,
		environment:        *environment,
		postgreSQLUser:     *postgreSQLUser,
		postgreSQLPassword: *postgreSQLPassword,
		postgreSQLName:     *postgreSQLName,
		postgreSQLHost:     *postgreSQLHost,
		postgreSQLPort:     *postgreSQLPort,
		postgreSQLSSLMode:  *postgreSQLSSLMode,
		migrationsAction:   *migrationsAction,
		imageStoragePath:   *imageStoragePath,
		maxImageSize:       *maxImageSize,
		allowedImageTypes:  []string{"image/jpeg", "image/jpg", "image/png", "image/gif", "image/webp"},
	}
}

func (c *config) ServerAddress() string {
	return c.serverAddrs
}

func (c *config) Env() string {
	return c.environment
}

func (c *config) PostgreSQLUser() string {
	return c.postgreSQLUser
}

func (c *config) PostgreSQLPassword() string {
	return c.postgreSQLPassword
}

func (c *config) PostgreSQLName() string {
	return c.postgreSQLName
}

func (c *config) PostgreSQLHost() string {
	return c.postgreSQLHost
}

func (c *config) PostgreSQLPort() int {
	return c.postgreSQLPort
}

func (c *config) PostgreSQLSSLMode() string {
	return c.postgreSQLSSLMode
}

func (c *config) MigrationsAction() string {
	return c.migrationsAction
}

func (c *config) ImageStoragePath() string {
	return c.imageStoragePath
}

func (c *config) MaxImageSize() int64 {
	return c.maxImageSize
}

func (c *config) AllowedImageTypes() []string {
	return c.allowedImageTypes
}

package viper

import (
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

func TestViper(t *testing.T) {
	config := viper.New()
	assert.NotNil(t, config)
}

func TestJson(t *testing.T) {
	config := viper.New()

	// config.SetConfigName("config")
	// config.SetConfigType("json")
	config.SetConfigFile("config.json")
	config.AddConfigPath(".")

	// reading config (syarat untuk getting value)
	err := config.ReadInConfig()
	assert.Nil(t, err)

	// getting value
	assert.Equal(t, "viper", config.GetString("app.name"))
	assert.Equal(t, "Anya Forger", config.GetString("app.author"))
	assert.Equal(t, 3306, config.GetInt("database.port"))
	assert.True(t, config.GetBool("database.show_sql"))

}

func TestYaml(t *testing.T) {
	config := viper.New()
	// config.SetConfigName("config")
	// config.SetConfigType("yaml")
	config.SetConfigFile("config.yaml")
	config.AddConfigPath(".")

	// reading config (syarat untuk getting value)
	err := config.ReadInConfig()
	assert.Nil(t, err)

	// getting value
	assert.Equal(t, "viper", config.GetString("app.name"))
	assert.Equal(t, "Anya Forger", config.GetString("app.author"))
	assert.Equal(t, 3306, config.GetInt("database.port"))
	assert.True(t, config.GetBool("database.show_sql"))

}

func TestEnv(t *testing.T) {
	config := viper.New()
	// config.SetConfigName("config")
	// config.SetConfigType("env")
	config.SetConfigFile("config.env")
	config.AddConfigPath(".")

	config.AutomaticEnv() // untuk membaca dari environment variable

	// reading config (syarat untuk getting value)
	err := config.ReadInConfig()
	assert.Nil(t, err)

	// getting value
	assert.Equal(t, "viper", config.GetString("APP_NAME"))
	assert.Equal(t, "Anya Forger", config.GetString("APP_AUTHOR"))
	assert.Equal(t, 3306, config.GetInt("DATABASE_PORT"))
	assert.True(t, config.GetBool("DATABASE_SHOW_SQL"))

	// cara set env variable di terminal -> set [key]=[value]
	assert.Equal(t, "Hello", config.GetString("FROM_ENV"))

}

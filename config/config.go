package config

import (
	"net/url"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	Host     string   `env:"HOST" envDefault:"127.0.0.1"`
	Port     string   `env:"PORT" envDefault:"3000"`
	Database Database `envPrefix:"DB_"`
	OpenAI   OpenAI   `envPrefix:"OAI_"`
}

type Database struct {
	Host string `env:"HOST,required,notEmpty"`
	Port string `env:"PORT" envDefault:"5432"`
	User string `env:"USER" envDefault:"postgres"`
	Pass string `env:"PASS,required,notEmpty"`
	Name string `env:"NAME" envDefault:"alpha_signal"`
}

type OpenAI struct {
	BaseURL string `env:"BASE_URL,required,notEmpty"`
	APIKey  string `env:"API_KEY,required,notEmpty"`
	Model   string `env:"MODEL,required,notEmpty"`
}

func MustNew() *Config {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		panic(err)
	}
	return &cfg
}

func (db Database) URL() string {
	u := url.URL{
		Scheme: "postgres",
		Host:   db.Host + ":" + db.Port,
		Path:   db.Name,
	}
	u.User = url.UserPassword(db.User, db.Pass)
	query := u.Query()
	query.Set("connect_timeout", "10")
	query.Set("sslmode", "disable")
	u.RawQuery = query.Encode()
	return u.String()
}

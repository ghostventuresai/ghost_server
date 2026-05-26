package config

import (
	"path/filepath"
	"strings"

	"github.com/rs/zerolog"
)

type LetsEncrypt struct {
	Enabled      bool
	AcceptTOS    bool
	Cache        string
	DirectoryURL string
	Hosts        []string
}

type SSL struct {
	Enabled         bool
	RedirectToHTTPS bool
	ListenAddr      string
	Port            int
	CertFile        string
	CertKey         string
	LetsEncrypt     LetsEncrypt
}

type Stream struct {
	PingPeriodSeconds int
	AllowedOrigins    []string
}

type Cors struct {
	AllowOrigins []string
	AllowMethods []string
	AllowHeaders []string
}

type Server struct {
	KeepAlivePeriodSeconds int
	ListenAddr             string
	Port                   int
	SSL                    SSL
	ResponseHeaders        map[string]string
	Stream                 Stream
	Cors                   Cors
	TrustedProxies         []string
	SecureCookie           bool
}

type Database struct {
	Dialect    string
	Connection string
}

type DefaultUser struct {
	Name string
	Pass string
}

type OIDC struct {
	Enabled       bool
	Issuer        string
	ClientID      string
	ClientSecret  string
	UsernameClaim string
	RedirectURL   string
	AutoRegister  bool
	Scopes        []string
}

type Configuration struct {
	LogLevel          LogLevel
	Server            Server
	Database          Database
	DefaultUser       DefaultUser
	PassStrength      int
	UploadedImagesDir string
	PluginsDir        string
	Registration      bool
	OIDC              OIDC
	NoColor           string
}

// Get returns the configuration extracted from env variables.
func Get() (*Configuration, []FutureLog) {
	c := &Configuration{
		LogLevel: LogLevel(zerolog.InfoLevel),
		Server: Server{
			Port: 80,
			SSL: SSL{
				RedirectToHTTPS: true,
				Port:            443,
				LetsEncrypt: LetsEncrypt{
					Cache: "data/certs",
				},
			},
			Stream: Stream{
				PingPeriodSeconds: 45,
			},
		},
		Database: Database{
			Dialect:    "sqlite3",
			Connection: "data/gotify.db",
		},
		DefaultUser: DefaultUser{
			Name: "admin",
			Pass: "admin",
		},
		PassStrength:      10,
		UploadedImagesDir: "data/images",
		PluginsDir:        "data/plugins",
		OIDC: OIDC{
			UsernameClaim: "preferred_username",
			AutoRegister:  true,
			Scopes:        []string{"openid", "profile", "email"},
		},
	}

	logs := loadFiles()

	add := func(err error) {
		if err != nil {
			logs = append(logs, futureFatal(err.Error()))
		}
	}

	add(parseInt(&c.Server.KeepAlivePeriodSeconds, "GOTIFY_SERVER_KEEPALIVEPERIODSECONDS"))
	add(parseString(&c.Server.ListenAddr, "GOTIFY_SERVER_LISTENADDR"))
	add(parseInt(&c.Server.Port, "GOTIFY_SERVER_PORT"))

	add(parseBool(&c.Server.SSL.Enabled, "GOTIFY_SERVER_SSL_ENABLED"))
	add(parseBool(&c.Server.SSL.RedirectToHTTPS, "GOTIFY_SERVER_SSL_REDIRECTTOHTTPS"))
	add(parseString(&c.Server.SSL.ListenAddr, "GOTIFY_SERVER_SSL_LISTENADDR"))
	add(parseInt(&c.Server.SSL.Port, "GOTIFY_SERVER_SSL_PORT"))
	add(parseString(&c.Server.SSL.CertFile, "GOTIFY_SERVER_SSL_CERTFILE"))
	add(parseString(&c.Server.SSL.CertKey, "GOTIFY_SERVER_SSL_CERTKEY"))

	add(parseBool(&c.Server.SSL.LetsEncrypt.Enabled, "GOTIFY_SERVER_SSL_LETSENCRYPT_ENABLED"))
	add(parseBool(&c.Server.SSL.LetsEncrypt.AcceptTOS, "GOTIFY_SERVER_SSL_LETSENCRYPT_ACCEPTTOS"))
	add(parseString(&c.Server.SSL.LetsEncrypt.Cache, "GOTIFY_SERVER_SSL_LETSENCRYPT_CACHE"))
	add(parseString(&c.Server.SSL.LetsEncrypt.DirectoryURL, "GOTIFY_SERVER_SSL_LETSENCRYPT_DIRECTORYURL"))
	add(parseList(&c.Server.SSL.LetsEncrypt.Hosts, "GOTIFY_SERVER_SSL_LETSENCRYPT_HOSTS"))

	add(parseMap(&c.Server.ResponseHeaders, "GOTIFY_SERVER_RESPONSEHEADERS"))

	add(parseInt(&c.Server.Stream.PingPeriodSeconds, "GOTIFY_SERVER_STREAM_PINGPERIODSECONDS"))
	add(parseList(&c.Server.Stream.AllowedOrigins, "GOTIFY_SERVER_STREAM_ALLOWEDORIGINS"))

	add(parseList(&c.Server.Cors.AllowOrigins, "GOTIFY_SERVER_CORS_ALLOWORIGINS"))
	add(parseList(&c.Server.Cors.AllowMethods, "GOTIFY_SERVER_CORS_ALLOWMETHODS"))
	add(parseList(&c.Server.Cors.AllowHeaders, "GOTIFY_SERVER_CORS_ALLOWHEADERS"))

	add(parseList(&c.Server.TrustedProxies, "GOTIFY_SERVER_TRUSTEDPROXIES"))
	add(parseBool(&c.Server.SecureCookie, "GOTIFY_SERVER_SECURECOOKIE"))

	add(parseString(&c.Database.Dialect, "GOTIFY_DATABASE_DIALECT"))
	add(parseString(&c.Database.Connection, "GOTIFY_DATABASE_CONNECTION"))

	add(parseString(&c.DefaultUser.Name, "GOTIFY_DEFAULTUSER_NAME"))
	add(parseString(&c.DefaultUser.Pass, "GOTIFY_DEFAULTUSER_PASS"))

	add(parseInt(&c.PassStrength, "GOTIFY_PASSSTRENGTH"))
	add(parseString(&c.UploadedImagesDir, "GOTIFY_UPLOADEDIMAGESDIR"))
	add(parseString(&c.PluginsDir, "GOTIFY_PLUGINSDIR"))
	add(parseBool(&c.Registration, "GOTIFY_REGISTRATION"))

	add(parseBool(&c.OIDC.Enabled, "GOTIFY_OIDC_ENABLED"))
	add(parseString(&c.OIDC.Issuer, "GOTIFY_OIDC_ISSUER"))
	add(parseString(&c.OIDC.ClientID, "GOTIFY_OIDC_CLIENTID"))
	add(parseString(&c.OIDC.ClientSecret, "GOTIFY_OIDC_CLIENTSECRET"))
	add(parseString(&c.OIDC.UsernameClaim, "GOTIFY_OIDC_USERNAMECLAIM"))
	add(parseString(&c.OIDC.RedirectURL, "GOTIFY_OIDC_REDIRECTURL"))
	add(parseBool(&c.OIDC.AutoRegister, "GOTIFY_OIDC_AUTOREGISTER"))
	add(parseList(&c.OIDC.Scopes, "GOTIFY_OIDC_SCOPES"))

	add(parseString(&c.NoColor, "NOCOLOR"))

	addTrailingSlashToPaths(c)

	return c, logs
}

func addTrailingSlashToPaths(conf *Configuration) {
	if !strings.HasSuffix(conf.UploadedImagesDir, "/") && !strings.HasSuffix(conf.UploadedImagesDir, "\\") {
		conf.UploadedImagesDir += string(filepath.Separator)
	}
}

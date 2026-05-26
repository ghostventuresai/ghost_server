package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/gotify/server/v2/mode"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
)

var (
	files         = []string{"gotify-server.env.local", "gotify-server.env"}
	absoluteFiles = []string{"/etc/gotify/server.env"}
	osExecutable  = os.Executable
	osStat        = os.Stat
)

func loadFiles() []FutureLog {
	var logs []FutureLog
	dir, log := getExecutableOrWorkDir()
	if log != nil {
		logs = append(logs, *log)
	}

	for _, file := range getFiles(dir) {
		_, fileErr := osStat(file)
		if fileErr == nil {
			if err := godotenv.Load(file); err != nil {
				logs = append(logs, futureFatal(fmt.Sprintf("cannot load file %s: %s", file, err)))
			} else {
				logs = append(logs, FutureLog{
					Level: zerolog.InfoLevel,
					Msg:   fmt.Sprintf("Loading file %s", file),
				})
			}
		} else if os.IsNotExist(fileErr) {
			continue
		} else {
			logs = append(logs, FutureLog{
				Level: zerolog.WarnLevel,
				Msg:   fmt.Sprintf("cannot read file %s because %s", file, fileErr),
			})
		}
	}
	return logs
}

func getExecutableOrWorkDir() (string, *FutureLog) {
	dir, err := getExecutableDir()
	// when using `go run main.go` the executable lives in th temp directory therefore the env.development
	// will not be read, this enforces that the current work directory is used in dev mode.
	if err != nil || mode.Get() == mode.Dev {
		return filepath.Dir("."), err
	}
	return dir, nil
}

func getExecutableDir() (string, *FutureLog) {
	ex, err := osExecutable()
	if err != nil {
		return "", &FutureLog{
			Level: zerolog.ErrorLevel,
			Msg:   "Could not get path of executable using working directory instead. " + err.Error(),
		}
	}
	return filepath.Dir(ex), nil
}

func getFiles(relativeTo string) []string {
	var result []string
	if configFile := os.Getenv("GOTIFY_CONFIG_FILE"); configFile != "" {
		result = append(result, configFile)
	}
	for _, file := range files {
		result = append(result, filepath.Join(relativeTo, file))
	}
	if configHome := getConfigHome(); configHome != "" {
		result = append(result, filepath.Join(configHome, "gotify/gotify-server.env"))
	}
	result = append(result, absoluteFiles...)
	return result
}

func getConfigHome() string {
	if configHome := os.Getenv("XDG_CONFIG_HOME"); configHome != "" {
		return configHome
	}
	if homeDir, err := os.UserHomeDir(); err == nil {
		return filepath.Join(homeDir, ".config")
	}
	return ""
}

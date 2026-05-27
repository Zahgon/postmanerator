package configuration

import (
	"errors"
	"io"
	"os"
)

type Configuration struct {
	Out                                        io.Writer
	ThemesRepository                           string
	SleepTimeBetweenEachThemeDownloadInSeconds int
	CollectionFile                             string
	EnvironmentFile                            string
	UsedTheme                                  string
	OutputFile                                 string
	Watch                                      bool
	ThemeLocalName                             string
	IgnoredRequestHeaders                      StringsFlag
	IgnoredResponseHeaders                     StringsFlag
	ThemesDirectory                            string
	Args                                       []string
}

const (
	defaultThemesRepository = "https://raw.githubusercontent.com/aubm/postmanerator-themes/master/.gitmodules"
	postmaneratorPathEnv    = "POSTMANERATOR_PATH"
	homeEnv                 = "HOME"
	userProfileEnv          = "USERPROFILE"
)

var (
	InitErr error
	Config  = &Configuration{
		Out:              os.Stdout,
		ThemesRepository: defaultThemesRepository,
		SleepTimeBetweenEachThemeDownloadInSeconds: 3,
	}
	errThemesNoDirectory = errors.New(`An error occurred while trying to determine which directory to use for themes.
As a workaround, you can define the POSTMANERATOR_PATH environment variable.
Please consult the documentation here https://github.com/aubm/postmanerator and feel free to submit an issue.`)
)

func Init() { _ = "STUB: not implemented"; return }

func parseCommandFlags() { _ = "STUB: not implemented"; return }

func parseThemesDir() error { _ = "STUB: not implemented"; return nil }

func getThemesDir() (string, error) { _ = "STUB: not implemented"; return "", nil }

func getThemesBaseDir() (string, error) { _ = "STUB: not implemented"; return "", nil }

func getUserHomeDir() (string, error) { _ = "STUB: not implemented"; return "", nil }

func checkOrCreateThemesDir(themesDir string) error { _ = "STUB: not implemented"; return nil }

func parseCommandArgs() { _ = "STUB: not implemented"; return }

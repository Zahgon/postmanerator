package main

import (
	"fmt"

	"github.com/aubm/postmanerator/commands"
	"github.com/aubm/postmanerator/configuration"
	"github.com/aubm/postmanerator/postman"
	"github.com/aubm/postmanerator/themes"
	"github.com/aubm/postmanerator/utils"
)

var (
	config               = configuration.Config
	errUnknownCmd        = fmt.Errorf("Command not found, please see the documentation at https://github.com/aubm/postmanerator")
	themeManager         = &themes.Manager{}
	themeRenderer        = &themes.Renderer{}
	gitAgent             = &utils.GitAgent{}
	collectionBuilder    = &postman.CollectionBuilder{}
	collectionV210Parser = &postman.CollectionV210Parser{}
	environmentBuilder   = &postman.EnvironmentBuilder{}
	defaultCommand       = &commands.Default{}
	getThemeCommand      = &commands.GetTheme{}
	deleteThemeCommand   = &commands.DeleteTheme{}
	listThemesCommand    = &commands.ListThemes{}
	availableCommands    = []commands.Command{}
)

func init() {
	checkAndPrintErr(_init())
}

func _init() error { _ = "STUB: not implemented"; return nil }

func main() {
	checkAndPrintErr(configuration.InitErr)
	checkAndPrintErr(_main())
}

func _main() (err error) { _ = "STUB: not implemented"; return nil }

func evaluateUserCommand() string { _ = "STUB: not implemented"; return "" }

func checkAndPrintErr(err error) { _ = "STUB: not implemented"; return }

package themes

import (
	"errors"
	"io"
	"os"
	"regexp"

	"github.com/aubm/postmanerator/configuration"
	"github.com/aubm/postmanerator/utils"
)

var (
	ErrThemeNotFound = errors.New("Theme not found")
	gitUrlRegexp     = regexp.MustCompile(`(https?:\/\/)|(git@)`)
)

type Manager struct {
	Config *configuration.Configuration `inject:""`
	Cloner interface {
		Clone(args []string, options utils.CloneOptions) error
	} `inject:""`
}

func (m *Manager) Delete(theme string) error { _ = "STUB: not implemented"; return nil }

func (m *Manager) List() ([]string, error) { _ = "STUB: not implemented"; return nil, nil }

func (m *Manager) Download(theme string) (err error) { _ = "STUB: not implemented"; return nil }

func (m *Manager) isGitUrl(theme string) bool { _ = "STUB: not implemented"; return false }

func (m *Manager) getThemeURL(themeName string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (m *Manager) getThemesListReader() (io.ReadCloser, error) {
	_ = "STUB: not implemented"
	return *new(io.ReadCloser), nil
}

func (m *Manager) searchForThemeUrlInThemeList(themeList io.Reader, themeNameToSearch string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (m *Manager) clone(url string, localName string) error { _ = "STUB: not implemented"; return nil }

func (m *Manager) Open(themeName string) (*Theme, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m *Manager) getThemePath(theme string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (m *Manager) directoryExists(dir string) bool { _ = "STUB: not implemented"; return false }

func (m *Manager) listThemeFiles(themePath string) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m *Manager) readDir(directory string) ([]os.FileInfo, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

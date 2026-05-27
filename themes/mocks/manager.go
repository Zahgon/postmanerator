package mocks_test

import (
	. "github.com/aubm/postmanerator/themes"
	"github.com/stretchr/testify/mock"
)

type MockThemeManager struct {
	mock.Mock
}

func (m *MockThemeManager) List() ([]string, error) { _ = "STUB: not implemented"; return nil, nil }

func (m *MockThemeManager) Download(themeName string) error { _ = "STUB: not implemented"; return nil }

func (m *MockThemeManager) Delete(theme string) error { _ = "STUB: not implemented"; return nil }

func (m *MockThemeManager) Open(themeName string) (*Theme, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

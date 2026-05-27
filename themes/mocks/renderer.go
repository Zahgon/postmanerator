package mocks_test

import (
	"io"

	"github.com/aubm/postmanerator/postman"
	. "github.com/aubm/postmanerator/themes"
	"github.com/stretchr/testify/mock"
)

type MockThemeRenderer struct {
	mock.Mock
}

func (m *MockThemeRenderer) Render(w io.Writer, theme *Theme, collection postman.Collection) error {
	_ = "STUB: not implemented"
	return nil
}

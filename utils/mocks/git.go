package mocks_test

import (
	. "github.com/aubm/postmanerator/utils"

	"github.com/stretchr/testify/mock"
)

type MockGitAgent struct {
	mock.Mock
}

func (m *MockGitAgent) Clone(args []string, options CloneOptions) error {
	_ = "STUB: not implemented"
	return nil
}

package mocks_test

import (
	. "github.com/aubm/postmanerator/postman"
	"github.com/stretchr/testify/mock"
)

type MockEnvironmentBuilder struct {
	mock.Mock
}

func (m *MockEnvironmentBuilder) FromFile(file string) (Environment, error) {
	_ = "STUB: not implemented"
	return *new(Environment), nil
}

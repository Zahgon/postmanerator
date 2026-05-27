package mocks_test

import (
	. "github.com/aubm/postmanerator/postman"
	"github.com/stretchr/testify/mock"
)

type MockCollectionBuilder struct {
	mock.Mock
}

func (m *MockCollectionBuilder) FromFile(file string, options BuilderOptions) (Collection, error) {
	_ = "STUB: not implemented"
	return *new(Collection), nil
}

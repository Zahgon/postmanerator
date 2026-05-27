package postman

import (
	"errors"

	"github.com/robertkrimen/otto"
)

var (
	ErrRequestNotFound  = errors.New("request not found")
	ErrAllParsersFailed = errors.New("failed to parse collection file, all parsers failed")
)

type CollectionBuilder struct {
	Parsers []interface {
		CanParse(contents []byte) bool
		Parse(contents []byte, options BuilderOptions) (Collection, error)
	}
}

func (c *CollectionBuilder) FromFile(file string, options BuilderOptions) (col Collection, err error) {
	_ = "STUB: not implemented"
	return *new(Collection), nil
}

func (c *CollectionBuilder) readCollectionFile(file string, options BuilderOptions) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *CollectionBuilder) parseCollection(contents []byte, options BuilderOptions) (Collection, error) {
	_ = "STUB: not implemented"
	return *new(Collection), nil
}

func (c *CollectionBuilder) extractStructuresDefinition(col *Collection) {
	_ = "STUB: not implemented"
	return
}

func (c *CollectionBuilder) extractCollectionTests(col *Collection) []string {
	_ = "STUB: not implemented"
	return nil
}

func (c *CollectionBuilder) extractFolderTests(folder Folder) []string {
	_ = "STUB: not implemented"
	return nil
}

func (c *CollectionBuilder) extractCodeFragments(input string) []string {
	_ = "STUB: not implemented"
	return nil
}

func (c *CollectionBuilder) nextCodeFragment(input string) (string, string) {
	_ = "STUB: not implemented"
	return "", ""
}

func (c *CollectionBuilder) getStructureDefinition(srcVal otto.Value) (StructureDefinition, error) {
	_ = "STUB: not implemented"
	return *new(StructureDefinition), nil
}

// Get structure name

// Get structure description

// Get structure fields

// Get field name

// Get field description

// Get field type

type BuilderOptions struct {
	IgnoredRequestHeaders  []string
	IgnoredResponseHeaders []string
	EnvironmentVariables   Environment
}

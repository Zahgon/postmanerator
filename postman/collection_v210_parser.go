package postman

type CollectionV210Parser struct{}

func (p *CollectionV210Parser) CanParse(contents []byte) bool {
	_ = "STUB: not implemented"
	// TODO: compare json schema value
	return false
}

func (p *CollectionV210Parser) Parse(contents []byte, options BuilderOptions) (Collection, error) {
	_ = "STUB: not implemented"
	return *new(Collection), nil
}

func (p *CollectionV210Parser) buildCollection(src collectionV210, options BuilderOptions) (Collection, error) {
	_ = "STUB: not implemented"
	return *new(Collection), nil
}

func (p *CollectionV210Parser) computeItem(parentFolder *Folder, items []collectionV210Item, options BuilderOptions) error {
	_ = "STUB: not implemented"
	return nil
}

// item is a folder

// item is a request

func (p *CollectionV210Parser) parseRequestTests(item collectionV210Item) string {
	_ = "STUB: not implemented"
	return ""
}

func (p *CollectionV210Parser) parseRequestPathVariables(item collectionV210Item) []KeyValuePair {
	_ = "STUB: not implemented"
	return nil
}

func (p *CollectionV210Parser) parseRequestPayloadParams(item collectionV210Item) []KeyValuePair {
	_ = "STUB: not implemented"
	return nil
}

func (p *CollectionV210Parser) parseRequestHeaders(item collectionV210Item, options BuilderOptions) []KeyValuePair {
	_ = "STUB: not implemented"
	return nil
}

func (p *CollectionV210Parser) parseRequestResponses(item collectionV210Item, options BuilderOptions) []Response {
	_ = "STUB: not implemented"
	return nil
}

func (p *CollectionV210Parser) parseResponseHeaders(headers []collectionV210KeyValuePair, options BuilderOptions) []KeyValuePair {
	_ = "STUB: not implemented"
	return nil
}

func containsString(target []string, symbol string) bool { _ = "STUB: not implemented"; return false }

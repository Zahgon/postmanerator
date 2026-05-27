package postman

type EnvironmentBuilder struct{}

func (b *EnvironmentBuilder) FromFile(file string) (Environment, error) {
	_ = "STUB: not implemented"
	return *new(Environment), nil
}

type environmentExport struct {
	Values []struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	} `json:"values"`
}

package configuration

type StringsFlag struct {
	Values []string
}

func (sf StringsFlag) String() string { _ = "STUB: not implemented"; return "" }

func (sf *StringsFlag) Set(value string) error { _ = "STUB: not implemented"; return nil }

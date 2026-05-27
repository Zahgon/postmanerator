package utils

type GitAgent struct{}

func (c GitAgent) Clone(args []string, options CloneOptions) error {
	_ = "STUB: not implemented"
	return nil
}

type CloneOptions struct {
	TargetDirectory string
}

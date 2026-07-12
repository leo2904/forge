package pipeline

import "github.com/leo2904/forge/domain"

type State struct {
	Operation domain.Operation
	Profile   domain.Profile
	Output    string
}

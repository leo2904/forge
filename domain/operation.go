package domain

import "strings"

type OperationType string

const OperationTypeQuery OperationType = "query"

type Operation struct {
	Type  OperationType
	Input string
}

func NewQueryOperation(input string) Operation {
	return Operation{
		Type:  OperationTypeQuery,
		Input: strings.TrimSpace(input),
	}
}

package corecontract

import "fmt"

func wrapParseError(err error) error {
	return fmt.Errorf("parse: %w", err)
}

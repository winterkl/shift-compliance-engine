package error_utils

import (
	"fmt"
	"log"
)

func NewWrapLogError(pkgName, fnName, childFn string, wErr error) error {
	log.Printf("%s --> %s --> %s: %v", pkgName, fnName, childFn, wErr)
	return fmt.Errorf("%s --> %s --> %s: %w", pkgName, fnName, childFn, wErr)
}

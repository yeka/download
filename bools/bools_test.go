package bools_test

import (
	"testing"

	"github.com/yeka/download/bools"
)

func TestNewBools(t *testing.T) {
	b := bools.NewBools(15)
	b.Set(16)
	t.Error(len(b), b, b.Length())
}

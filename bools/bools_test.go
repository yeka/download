package bools_test

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"github.com/yeka/download/bools"
)

func TestBooleans(t *testing.T) {
	b := bools.New(9)
	b.Set(8)
	b.Set(7)
	b.Set(6)
	b.Set(5)
	b.Set(4)
	expect := "f001"
	res := b.Hex()
	if res != expect {
		t.Errorf("exect %v, got %v", expect, res)
	}
}

func TestMarshal(t *testing.T) {
	bo := bools.New(1)
	b, err := json.Marshal(bo)
	if err != nil {
		t.Error(err)
	}
	if string(b) != `"00"` {
		t.Error(string(b))
	}
}

func TestUnarshal(t *testing.T) {
	var bo bools.Booleans
	err := json.Unmarshal([]byte(`"0F"`), &bo)
	if err != nil {
		t.Error(err)
	}
	if bo.Length() != 1 || bo.Val(0) != 15 {
		t.Error(&bo)
	}
}

func TestConcurre(t *testing.T) {
	bo := bools.New(800)
	wg := sync.WaitGroup{}
	for i := range 800 {
		wg.Go(func() {
			bo.Set(i, true)
		})
	}
	wg.Wait()
	if bo.Hex() != strings.Repeat("ff", 100) {
		t.Error(bo.Hex())
	}
}

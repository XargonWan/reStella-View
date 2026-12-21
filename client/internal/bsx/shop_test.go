package bsx

import (
	"bytes"
	"testing"
)

func TestShopItemRecord(t *testing.T) {
	b, err := itemEntry(Item{ID: 7, Name: "Test", Desc: "Description", Usage: "Hello", Price: 1234, OneUse: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(b) != 171 {
		t.Fatalf("length %d", len(b))
	}
	if b[0] != 7 || b[23] != 0x79 || !bytes.Equal(b[132:144], []byte("000000001234")) || b[144] != 0 {
		t.Fatalf("invalid item record: %x", b)
	}
	if _, err := itemEntry(Item{Price: 1000000000000}); err == nil {
		t.Fatal("accepted oversized price")
	}
}

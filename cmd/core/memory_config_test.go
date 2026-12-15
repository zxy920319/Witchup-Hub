package main

import "testing"

func TestMemorySourceDisabledByDefault(t *testing.T) {
	if source, err := configuredMemory(nil, "", ""); source != nil || err != nil {
		t.Fatal(source, err)
	}
	for _, c := range [][2]string{{"42", ""}, {"", "main"}, {"x", "main"}, {"42", "main"}} {
		if source, err := configuredMemory(nil, c[0], c[1]); source != nil || err == nil {
			t.Fatal(c, source, err)
		}
	}
}

package glossary

import (
	"testing"
)

func TestGlossaryEntriesComplete(t *testing.T) {
	for k, e := range Entries {
		if e.Term == "" || e.Definition == "" {
			t.Errorf("glossary %q is incomplete", k)
		}
		for _, inner := range glossaryKeysIn(e.Definition) {
			if _, ok := Entries[inner]; !ok {
				t.Errorf("glossary %q links unknown term %q", k, inner)
			}
		}
	}
}

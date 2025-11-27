package hello

import "testing"

func TestSayHello(t *testing.T) {
	subtests := []struct {
		tests  []string
		result string
	}{
		{
			result: "Hello,world!",
		},
		{
			tests:  []string{"nishok", "anand"},
			result: "Hello,nishok,anand",
		},
	}
	for _, st := range subtests {
		if s := SayHello(st.tests); s != st.result {
			t.Errorf("[Error] in test, want %s got %s", st.tests, st.result)
		}
	}
}

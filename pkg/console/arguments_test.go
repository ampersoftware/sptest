package console

import "testing"

func TestArguments_CheckTheCount(t *testing.T) {
	cmd := NewCommand("test", func(Command, []string) error { return nil })
	call(t, cmd)
	cases := []struct {
		name      string
		validator Arguments
		args      []string
		wantErr   bool
	}{
		{"NoArgs accepts none", NoArgs, nil, false},
		{"NoArgs rejects one", NoArgs, []string{"a"}, true},
		{"MinimumArgs accepts enough", MinimumArgs(1), []string{"a"}, false},
		{"MinimumArgs rejects too few", MinimumArgs(1), nil, true},
		{"MaximumArgs accepts few enough", MaximumArgs(1), []string{"a"}, false},
		{"MaximumArgs rejects too many", MaximumArgs(1), []string{"a", "b"}, true},
	}

	for _, c := range cases {
		if err := c.validator(cmd, c.args); (err != nil) != c.wantErr {
			t.Errorf("%s: err = %v, want error %t", c.name, err, c.wantErr)
		}
	}
}

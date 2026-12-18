package sourcemod

import "testing"

func TestConVar_ParsesValuesLikeC(t *testing.T) {
	s := loadServer(t, ``)
	cases := []struct {
		value     string
		wantInt   int
		wantFloat float32
		wantBool  bool
	}{
		{"16", 16, 16, true},
		{"12abc", 12, 12, true},
		{"-3", -3, -3, true},
		{"1.5", 1, 1.5, true},
		{"", 0, 0, false},
		{"abc", 0, 0, false},
	}

	for _, c := range cases {
		cv := newConVar(s, "test", c.value, "", 0)

		if cv.Int() != c.wantInt || cv.Float() != c.wantFloat || cv.Bool() != c.wantBool {
			t.Errorf("%q: Int, Float, Bool = %d, %v, %t; want %d, %v, %t",
				c.value, cv.Int(), cv.Float(), cv.Bool(), c.wantInt, c.wantFloat, c.wantBool)
		}
	}
}

func TestConVar_SetStringKeepsTheDefault(t *testing.T) {
	s := loadServer(t, ``)
	cv := newConVar(s, "Test_Name", "1", "", 0)

	cv.SetString("2")

	if cv.String() != "2" || cv.Default() != "1" || cv.Name() != "Test_Name" {
		t.Errorf("String, Default, Name = %q, %q, %q", cv.String(), cv.Default(), cv.Name())
	}
}

func TestConVar_ClampsToItsBoundsLikeSource(t *testing.T) {
	s := loadServer(t, ``)
	cv := newConVar(s, "test", "5", "", 0)
	cv.hasMin, cv.minimum, cv.hasMax, cv.maximum = true, 1, true, 10

	cv.SetString("20")
	if cv.String() != "10.000000" {
		t.Errorf("SetString(20) = %q, want 10.000000", cv.String())
	}
	cv.setInt(-3)
	if cv.String() != "1" {
		t.Errorf("setInt(-3) = %q, want 1", cv.String())
	}
	cv.setFloat(2.5)
	if cv.String() != "2.500000" {
		t.Errorf("setFloat(2.5) = %q, want 2.500000", cv.String())
	}
	cv.SetString("7")
	if cv.String() != "7" {
		t.Errorf("SetString(7) = %q, want 7 as given", cv.String())
	}
}

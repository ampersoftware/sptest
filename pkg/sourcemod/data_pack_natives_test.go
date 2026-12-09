package sourcemod

import (
	"slices"
	"strings"
	"testing"
)

func TestDataPackNatives_ReadBackWhatWasWrittenInOrder(t *testing.T) {
	s := loadServer(t, `
public void Callback() {}

public void OnPluginStart()
{
	DataPack pack = new DataPack();
	pack.WriteCell(7);
	pack.WriteFloat(1.5);
	pack.WriteString("name");
	pack.WriteFunction(Callback);
	int cells[3] = {1, 2, 3};
	pack.WriteCellArray(cells, 3);
	float floats[2] = {0.5, 2.5};
	pack.WriteFloatArray(floats, 2);

	pack.Reset();
	int cell = pack.ReadCell();
	float f = pack.ReadFloat();
	char text[8];
	pack.ReadString(text, sizeof(text));
	Function fn = pack.ReadFunction();
	int readCells[3];
	pack.ReadCellArray(readCells, 3);
	float readFloats[2];
	pack.ReadFloatArray(readFloats, 2);
	PrintToServer("%d %.1f %s %d %d %d %.1f %d", cell, f, text, fn == Callback, readCells[2], readFloats[1] == 2.5, readFloats[0], pack.IsReadable());
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"7 1.5 name 1 3 1 0.5 0"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q", got, want)
	}
}

func TestDataPackNatives_OverwriteOrInsertMidPack(t *testing.T) {
	s := loadServer(t, `
public void OnPluginStart()
{
	Handle pack = CreateDataPack();
	WritePackCell(pack, 1);
	DataPackPos second = GetPackPosition(pack);
	WritePackCell(pack, 2);
	WritePackCell(pack, 3);
	SetPackPosition(pack, second);
	WritePackCell(pack, 20);
	view_as<DataPack>(pack).WriteCell(15, true);

	ResetPack(pack);
	PrintToServer("%d %d %d %d", ReadPackCell(pack), ReadPackCell(pack), ReadPackCell(pack), ReadPackCell(pack));
	ResetPack(pack, true);
	PrintToServer("%d", IsPackReadable(pack, 1));
}
`)

	if err := s.Start(); err != nil {
		t.Fatal(err)
	}

	if got, want := s.Output(), []string{"3 15 20 1", "0"}; !slices.Equal(got, want) {
		t.Errorf("Output() = %q, want %q (arguments evaluate right to left)", got, want)
	}
}

func TestDataPackNatives_RejectReadingTheWrongTypeOrPastTheEnd(t *testing.T) {
	for _, tc := range []struct{ body, want string }{
		{`pack.WriteCell(1); pack.Reset(); pack.ReadFloat();`, "invalid data pack type (got 1 / expected 2)"},
		{`pack.ReadCell();`, "data pack operation is out of bounds"},
		{`pack.Position = view_as<DataPackPos>(2);`, "invalid data pack position, 2 is out of bounds (0)"},
		{`int cells[2]; pack.WriteCellArray(cells, 2); pack.Reset(); pack.ReadCellArray(cells, 1);`, "input buffer too small (needed 2, got 1)"},
	} {
		s := loadServer(t, `
public void OnPluginStart()
{
	DataPack pack = new DataPack();
	`+tc.body+`
}
`)

		if err := s.Start(); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("Start() with %s = %v, want %q", tc.body, err, tc.want)
		}
	}
}

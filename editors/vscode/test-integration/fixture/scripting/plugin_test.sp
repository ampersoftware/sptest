#include "plugin.sp"
#include <sptest>

public void Test_Small()
{
	SPTest_AssertEquals(1, Classify(3));
}

public void Test_Fails()
{
	SPTest_AssertEquals(2, Classify(3), "classify");
}

public void Test_Skips()
{
	SPTest_Skip("not yet");
}

package health

import "testing"

func TestCheck(t *testing.T) {
	st := Check("ZeroTrust_Proxy")
	if !st.Healthy {
		t.Fatal("expected healthy status")
	}
}

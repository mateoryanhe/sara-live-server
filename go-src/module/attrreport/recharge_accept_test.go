package attrreport

import "testing"

func TestTjRechargeArrivedEventName(t *testing.T) {
	if got := tjRechargeArrivedEventName(true); got != EventNamePurchase {
		t.Fatalf("first: got %q want %q", got, EventNamePurchase)
	}
	if got := tjRechargeArrivedEventName(false); got != EventNameRecharge {
		t.Fatalf("repeat: got %q want %q", got, EventNameRecharge)
	}
}

func TestShouldPostTJRechargeEvent_otherEventsAlwaysAllowed(t *testing.T) {
	for _, name := range []string{EventNamePurchase, EventNameInitiateCheckout, EventNameCompleteRegistration} {
		if !shouldPostTJRechargeEvent(name) {
			t.Fatalf("event %q should pass gate", name)
		}
	}
}

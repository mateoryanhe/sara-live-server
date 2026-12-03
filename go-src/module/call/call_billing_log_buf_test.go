package call

import "testing"

func TestConsumePendingBillingMinuteKeepsNetAmount(t *testing.T) {
	const orderId uint64 = 9001
	callBillingLogMu.Lock()
	delete(callBillingLogs, orderId)
	callBillingLogMu.Unlock()
	t.Cleanup(func() {
		callBillingLogMu.Lock()
		delete(callBillingLogs, orderId)
		callBillingLogMu.Unlock()
	})

	rememberCallBillingCharge(orderId, 11, 22, 33, 10, 10, false)
	rememberCallBillingCharge(orderId, 11, 22, 33, 10, 10, false)
	if !consumePendingBillingMinute(orderId, 10) {
		t.Fatal("expected in-memory minute to be consumed")
	}

	callBillingLogMu.Lock()
	item := callBillingLogs[orderId]
	callBillingLogMu.Unlock()
	if item == nil {
		t.Fatal("expected remaining billing log")
	}
	if item.minutes != 1 || item.billingAmount != 10 {
		t.Fatalf("pending = %d minutes, amount %v", item.minutes, item.billingAmount)
	}
	if consumePendingBillingMinute(orderId, 10) != true {
		t.Fatal("expected last minute to be consumed")
	}
	callBillingLogMu.Lock()
	_, still := callBillingLogs[orderId]
	callBillingLogMu.Unlock()
	if still {
		t.Fatal("expected empty pending log to be removed")
	}
	if consumePendingBillingMinute(orderId, 10) {
		t.Fatal("expected miss after pending log is gone")
	}
}

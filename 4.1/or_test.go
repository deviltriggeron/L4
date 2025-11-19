package or

import (
	"testing"
	"time"
)

func sig(after time.Duration) <-chan interface{} {
	c := make(chan interface{})
	go func() {
		defer close(c)
		time.Sleep(after)
	}()
	return c
}

func TestOr(t *testing.T) {
	start := time.Now()

	<-Or(
		sig(2*time.Minute),
		sig(29*time.Second),
		sig(1*time.Minute),
		sig(31*time.Second),
		sig(5*time.Minute),
	)

	elapsed := time.Since(start)
	if elapsed < 28*time.Second || elapsed > 30*time.Second {
		t.Errorf("expected ~39 second, got %v", elapsed)
	}
}

func TestOrOneChannel(t *testing.T) {
	start := time.Now()

	<-Or(
		sig(500 * time.Millisecond),
	)

	elapsed := time.Since(start)
	if elapsed < 450*time.Millisecond || elapsed > 550*time.Millisecond {
		t.Errorf("expected ~500ms, got %v", elapsed)
	}
}

func TestOrNoChannel(t *testing.T) {
	ch := Or()
	if ch != nil {
		t.Error("expected nil channel when no channels are provided")
	}
}

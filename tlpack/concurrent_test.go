package tlpack

import (
	"sync"
	"testing"
	"time"

	"go.uber.org/goleak"
)

func TestConcurrentRegistrySwap(t *testing.T) {
	v1 := compileText(t, miniSchemaV1)
	v2 := compileText(t, miniSchemaV2)
	plan, _ := v2.PlanByName("holder")
	obj := NewObject(plan)
	obj.Set("name", VString("n"))
	obj.Set("body", VObject(buildInner(t, v2, 1, "one")))
	wire, err := Encode(obj)
	if err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	stop := make(chan struct{})
	for worker := 0; worker < 4; worker++ {
		group.Add(1)
		go func() {
			defer group.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				DecodeWith(v2, wire, Limits{})
				Encode(obj)
			}
		}()
	}
	group.Add(1)
	go func() {
		defer group.Done()
		for index := 0; index < 200; index++ {
			Set(v1)
			Set(v2)
		}
		Set(v2)
	}()
	time.Sleep(50 * time.Millisecond)
	close(stop)
	group.Wait()
	goleak.VerifyNone(t)
}

package dispatch_test

import (
	"errors"
	"testing"

	"github.com/LYH2263/go-mail-dispatch/internal/dispatch"
	"github.com/LYH2263/go-mail-dispatch/internal/errs"
	"github.com/LYH2263/go-mail-dispatch/internal/mail"
)

func TestPermanentNoRetry(t *testing.T) {
	st := &mail.Stub{Fail: true}
	d := dispatch.New(st)
	err := d.Send("a@b.c", "x")
	if !errors.Is(err, errs.ErrPermanent) {
		t.Fatalf("%v", err)
	}
	if st.Calls != 1 {
		t.Fatalf("calls=%d", st.Calls)
	}
}

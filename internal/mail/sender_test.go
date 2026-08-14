package mail_test

import (
	"errors"
	"testing"

	"github.com/LYH2263/go-mail-dispatch/internal/errs"
	"github.com/LYH2263/go-mail-dispatch/internal/mail"
)

func TestStubPermanent(t *testing.T) {
	s := &mail.Stub{Fail: true}
	err := s.Send("a", "b")
	if !errors.Is(err, errs.ErrPermanent) {
		t.Fatal(err)
	}
}

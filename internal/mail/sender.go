package mail

import (
	"fmt"

	"github.com/LYH2263/go-mail-dispatch/internal/errs"
)

type Sender interface {
	Send(to, body string) error
}

type Stub struct {
	Fail  bool
	Calls int
}

func (s *Stub) Send(to, body string) error {
	s.Calls++
	if s.Fail {
		return fmt.Errorf("smtp: %w", errs.ErrPermanent)
	}
	return nil
}

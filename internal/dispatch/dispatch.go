package dispatch

import (
	"errors"

	"github.com/LYH2263/go-mail-dispatch/internal/errs"
	"github.com/LYH2263/go-mail-dispatch/internal/mail"
)

type Dispatcher struct {
	S     mail.Sender
	Tries int
}

func New(s mail.Sender) *Dispatcher { return &Dispatcher{S: s, Tries: 3} }

func (d *Dispatcher) Send(to, body string) error {
	var last error
	for i := 0; i < d.Tries; i++ {
		err := d.S.Send(to, body)
		if err == nil {
			return nil
		}
		last = err

		if errors.Is(err, errs.ErrPermanent) {
			return err
		}

	}
	return last
}

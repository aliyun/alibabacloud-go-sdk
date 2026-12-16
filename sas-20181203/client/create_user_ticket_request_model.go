// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateUserTicketRequest interface {
	dara.Model
	String() string
	GoString() string
}

type CreateUserTicketRequest struct {
}

func (s CreateUserTicketRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateUserTicketRequest) GoString() string {
	return s.String()
}

func (s *CreateUserTicketRequest) Validate() error {
	return dara.Validate(s)
}

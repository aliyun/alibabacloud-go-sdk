// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetUserPhoneRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetUserPhoneRequest struct {
}

func (s GetUserPhoneRequest) String() string {
	return dara.Prettify(s)
}

func (s GetUserPhoneRequest) GoString() string {
	return s.String()
}

func (s *GetUserPhoneRequest) Validate() error {
	return dara.Validate(s)
}

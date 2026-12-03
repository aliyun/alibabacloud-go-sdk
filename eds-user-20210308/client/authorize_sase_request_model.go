// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAuthorizeSaseRequest interface {
	dara.Model
	String() string
	GoString() string
}

type AuthorizeSaseRequest struct {
}

func (s AuthorizeSaseRequest) String() string {
	return dara.Prettify(s)
}

func (s AuthorizeSaseRequest) GoString() string {
	return s.String()
}

func (s *AuthorizeSaseRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteCustomRoleRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DeleteCustomRoleRequest struct {
}

func (s DeleteCustomRoleRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteCustomRoleRequest) GoString() string {
	return s.String()
}

func (s *DeleteCustomRoleRequest) Validate() error {
	return dara.Validate(s)
}

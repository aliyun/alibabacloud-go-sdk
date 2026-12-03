// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckSasePermissionRequest interface {
	dara.Model
	String() string
	GoString() string
}

type CheckSasePermissionRequest struct {
}

func (s CheckSasePermissionRequest) String() string {
	return dara.Prettify(s)
}

func (s CheckSasePermissionRequest) GoString() string {
	return s.String()
}

func (s *CheckSasePermissionRequest) Validate() error {
	return dara.Validate(s)
}

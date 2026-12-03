// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCustomRolesRequest interface {
	dara.Model
	String() string
	GoString() string
}

type ListCustomRolesRequest struct {
}

func (s ListCustomRolesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCustomRolesRequest) GoString() string {
	return s.String()
}

func (s *ListCustomRolesRequest) Validate() error {
	return dara.Validate(s)
}

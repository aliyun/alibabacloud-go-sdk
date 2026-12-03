// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCustomRoleRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DescribeCustomRoleRequest struct {
}

func (s DescribeCustomRoleRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeCustomRoleRequest) GoString() string {
	return s.String()
}

func (s *DescribeCustomRoleRequest) Validate() error {
	return dara.Validate(s)
}

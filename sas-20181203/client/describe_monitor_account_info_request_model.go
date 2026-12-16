// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeMonitorAccountInfoRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DescribeMonitorAccountInfoRequest struct {
}

func (s DescribeMonitorAccountInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeMonitorAccountInfoRequest) GoString() string {
	return s.String()
}

func (s *DescribeMonitorAccountInfoRequest) Validate() error {
	return dara.Validate(s)
}

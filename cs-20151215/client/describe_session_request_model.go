// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSessionRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DescribeSessionRequest struct {
}

func (s DescribeSessionRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSessionRequest) GoString() string {
	return s.String()
}

func (s *DescribeSessionRequest) Validate() error {
	return dara.Validate(s)
}

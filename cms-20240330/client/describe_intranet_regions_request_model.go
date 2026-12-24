// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeIntranetRegionsRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DescribeIntranetRegionsRequest struct {
}

func (s DescribeIntranetRegionsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeIntranetRegionsRequest) GoString() string {
	return s.String()
}

func (s *DescribeIntranetRegionsRequest) Validate() error {
	return dara.Validate(s)
}

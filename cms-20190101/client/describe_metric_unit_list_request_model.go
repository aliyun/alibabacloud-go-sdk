// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeMetricUnitListRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DescribeMetricUnitListRequest struct {
}

func (s DescribeMetricUnitListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeMetricUnitListRequest) GoString() string {
	return s.String()
}

func (s *DescribeMetricUnitListRequest) Validate() error {
	return dara.Validate(s)
}

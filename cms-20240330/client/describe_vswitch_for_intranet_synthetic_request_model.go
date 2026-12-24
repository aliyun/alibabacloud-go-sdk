// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeVswitchForIntranetSyntheticRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DescribeVswitchForIntranetSyntheticRequest struct {
}

func (s DescribeVswitchForIntranetSyntheticRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeVswitchForIntranetSyntheticRequest) GoString() string {
	return s.String()
}

func (s *DescribeVswitchForIntranetSyntheticRequest) Validate() error {
	return dara.Validate(s)
}

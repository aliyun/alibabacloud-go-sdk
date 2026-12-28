// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSecurityGroupForIntranetSyntheticRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DescribeSecurityGroupForIntranetSyntheticRequest struct {
}

func (s DescribeSecurityGroupForIntranetSyntheticRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSecurityGroupForIntranetSyntheticRequest) GoString() string {
	return s.String()
}

func (s *DescribeSecurityGroupForIntranetSyntheticRequest) Validate() error {
	return dara.Validate(s)
}

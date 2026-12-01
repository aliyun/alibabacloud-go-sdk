// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSearchServerlessConfRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *DescribeSearchServerlessConfRequest
	GetDBClusterId() *string
}

type DescribeSearchServerlessConfRequest struct {
	// The ID of the parent PolarDB primary cluster, which is used to locate the associated Search cluster. This is not the Search cluster ID. This operation only manages Search and does not affect DB Serverless.
	//
	// This parameter is required.
	//
	// example:
	//
	// pc-bp10gr51qasnl****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
}

func (s DescribeSearchServerlessConfRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSearchServerlessConfRequest) GoString() string {
	return s.String()
}

func (s *DescribeSearchServerlessConfRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *DescribeSearchServerlessConfRequest) SetDBClusterId(v string) *DescribeSearchServerlessConfRequest {
	s.DBClusterId = &v
	return s
}

func (s *DescribeSearchServerlessConfRequest) Validate() error {
	return dara.Validate(s)
}

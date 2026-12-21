// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeRegionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAliUid(v int64) *DescribeRegionsRequest
	GetAliUid() *int64
	SetBizType(v string) *DescribeRegionsRequest
	GetBizType() *string
	SetQueryRegion(v string) *DescribeRegionsRequest
	GetQueryRegion() *string
}

type DescribeRegionsRequest struct {
	// The Alibaba Cloud account UID, which is typically injected by the gateway based on the caller identity.
	//
	// example:
	//
	// 127608589417****
	AliUid *int64 `json:"AliUid,omitempty" xml:"AliUid,omitempty"`
	// The business type, which is used to determine whether a special region uses a special management center. This takes effect when the supported business types configured for the special region include this value or **default**. If you do not specify this parameter, the default value is **default**. The valid values are driven by server-side configurations.
	//
	// example:
	//
	// default
	BizType *string `json:"BizType,omitempty" xml:"BizType,omitempty"`
	// Specifies the ID of the region to query. If you specify this parameter, only the endpoint information for the specified region is returned. If the region is not configured, an empty list is returned.
	//
	// example:
	//
	// cn-hangzhou
	QueryRegion *string `json:"QueryRegion,omitempty" xml:"QueryRegion,omitempty"`
}

func (s DescribeRegionsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeRegionsRequest) GoString() string {
	return s.String()
}

func (s *DescribeRegionsRequest) GetAliUid() *int64 {
	return s.AliUid
}

func (s *DescribeRegionsRequest) GetBizType() *string {
	return s.BizType
}

func (s *DescribeRegionsRequest) GetQueryRegion() *string {
	return s.QueryRegion
}

func (s *DescribeRegionsRequest) SetAliUid(v int64) *DescribeRegionsRequest {
	s.AliUid = &v
	return s
}

func (s *DescribeRegionsRequest) SetBizType(v string) *DescribeRegionsRequest {
	s.BizType = &v
	return s
}

func (s *DescribeRegionsRequest) SetQueryRegion(v string) *DescribeRegionsRequest {
	s.QueryRegion = &v
	return s
}

func (s *DescribeRegionsRequest) Validate() error {
	return dara.Validate(s)
}

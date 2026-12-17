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
	// example:
	//
	// 127608589417****
	AliUid *int64 `json:"AliUid,omitempty" xml:"AliUid,omitempty"`
	// example:
	//
	// default
	BizType *string `json:"BizType,omitempty" xml:"BizType,omitempty"`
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

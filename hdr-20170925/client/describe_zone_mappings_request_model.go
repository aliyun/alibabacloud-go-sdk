// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeZoneMappingsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSitePairId(v string) *DescribeZoneMappingsRequest
	GetSitePairId() *string
}

type DescribeZoneMappingsRequest struct {
	// The site pair ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// s-0007l1j3pd3vpljjlpv3
	SitePairId *string `json:"SitePairId,omitempty" xml:"SitePairId,omitempty"`
}

func (s DescribeZoneMappingsRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeZoneMappingsRequest) GoString() string {
	return s.String()
}

func (s *DescribeZoneMappingsRequest) GetSitePairId() *string {
	return s.SitePairId
}

func (s *DescribeZoneMappingsRequest) SetSitePairId(v string) *DescribeZoneMappingsRequest {
	s.SitePairId = &v
	return s
}

func (s *DescribeZoneMappingsRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateBlindWatermarkBucketRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegionId(v string) *CreateBlindWatermarkBucketRequest
	GetRegionId() *string
}

type CreateBlindWatermarkBucketRequest struct {
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s CreateBlindWatermarkBucketRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateBlindWatermarkBucketRequest) GoString() string {
	return s.String()
}

func (s *CreateBlindWatermarkBucketRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateBlindWatermarkBucketRequest) SetRegionId(v string) *CreateBlindWatermarkBucketRequest {
	s.RegionId = &v
	return s
}

func (s *CreateBlindWatermarkBucketRequest) Validate() error {
	return dara.Validate(s)
}

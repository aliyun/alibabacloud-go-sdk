// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelCreateImageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetImageId(v string) *CancelCreateImageRequest
	GetImageId() *string
	SetRegionId(v string) *CancelCreateImageRequest
	GetRegionId() *string
}

type CancelCreateImageRequest struct {
	// The image ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// m-gx2x1dhsmusr2****
	ImageId *string `json:"ImageId,omitempty" xml:"ImageId,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s CancelCreateImageRequest) String() string {
	return dara.Prettify(s)
}

func (s CancelCreateImageRequest) GoString() string {
	return s.String()
}

func (s *CancelCreateImageRequest) GetImageId() *string {
	return s.ImageId
}

func (s *CancelCreateImageRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CancelCreateImageRequest) SetImageId(v string) *CancelCreateImageRequest {
	s.ImageId = &v
	return s
}

func (s *CancelCreateImageRequest) SetRegionId(v string) *CancelCreateImageRequest {
	s.RegionId = &v
	return s
}

func (s *CancelCreateImageRequest) Validate() error {
	return dara.Validate(s)
}

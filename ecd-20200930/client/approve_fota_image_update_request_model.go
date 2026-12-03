// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iApproveFotaImageUpdateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetImageId(v string) *ApproveFotaImageUpdateRequest
	GetImageId() *string
	SetRegionId(v string) *ApproveFotaImageUpdateRequest
	GetRegionId() *string
	SetTaskUid(v string) *ApproveFotaImageUpdateRequest
	GetTaskUid() *string
}

type ApproveFotaImageUpdateRequest struct {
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
	// The ID of the image FOTA upgrade task.
	//
	// This parameter is required.
	//
	// example:
	//
	// aot-c4khwrp9ocml4****
	TaskUid *string `json:"TaskUid,omitempty" xml:"TaskUid,omitempty"`
}

func (s ApproveFotaImageUpdateRequest) String() string {
	return dara.Prettify(s)
}

func (s ApproveFotaImageUpdateRequest) GoString() string {
	return s.String()
}

func (s *ApproveFotaImageUpdateRequest) GetImageId() *string {
	return s.ImageId
}

func (s *ApproveFotaImageUpdateRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ApproveFotaImageUpdateRequest) GetTaskUid() *string {
	return s.TaskUid
}

func (s *ApproveFotaImageUpdateRequest) SetImageId(v string) *ApproveFotaImageUpdateRequest {
	s.ImageId = &v
	return s
}

func (s *ApproveFotaImageUpdateRequest) SetRegionId(v string) *ApproveFotaImageUpdateRequest {
	s.RegionId = &v
	return s
}

func (s *ApproveFotaImageUpdateRequest) SetTaskUid(v string) *ApproveFotaImageUpdateRequest {
	s.TaskUid = &v
	return s
}

func (s *ApproveFotaImageUpdateRequest) Validate() error {
	return dara.Validate(s)
}

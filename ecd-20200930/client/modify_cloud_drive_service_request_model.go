// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyCloudDriveServiceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAllowClientDisplay(v string) *ModifyCloudDriveServiceRequest
	GetAllowClientDisplay() *string
	SetAutoCreateUserEnable(v string) *ModifyCloudDriveServiceRequest
	GetAutoCreateUserEnable() *string
	SetAutoCreateUserMaxSize(v int64) *ModifyCloudDriveServiceRequest
	GetAutoCreateUserMaxSize() *int64
	SetCdsId(v string) *ModifyCloudDriveServiceRequest
	GetCdsId() *string
	SetCdsName(v string) *ModifyCloudDriveServiceRequest
	GetCdsName() *string
	SetMaxSize(v int64) *ModifyCloudDriveServiceRequest
	GetMaxSize() *int64
	SetRegionId(v string) *ModifyCloudDriveServiceRequest
	GetRegionId() *string
}

type ModifyCloudDriveServiceRequest struct {
	// Specifies whether to allow users to log on to the cloud disk by using a software client.
	//
	// example:
	//
	// ON
	AllowClientDisplay *string `json:"AllowClientDisplay,omitempty" xml:"AllowClientDisplay,omitempty"`
	// Specifies whether to automatically create a personal space for a cloud disk user after the user is successfully added in user management.
	//
	// example:
	//
	// ON
	AutoCreateUserEnable *string `json:"AutoCreateUserEnable,omitempty" xml:"AutoCreateUserEnable,omitempty"`
	// The maximum personal space capacity for a user during the automatic creation of a cloud disk user, in bytes.
	//
	// example:
	//
	// 536870912
	AutoCreateUserMaxSize *int64 `json:"AutoCreateUserMaxSize,omitempty" xml:"AutoCreateUserMaxSize,omitempty"`
	// The ID of the Wuying cloud disk.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou+cds-346063****
	CdsId *string `json:"CdsId,omitempty" xml:"CdsId,omitempty"`
	// The name of the Wuying cloud disk.
	//
	// example:
	//
	// Wuying cloud disk
	CdsName *string `json:"CdsName,omitempty" xml:"CdsName,omitempty"`
	// The maximum storage capacity of the cloud disk, in bytes.
	//
	// example:
	//
	// 536870912000
	MaxSize *int64 `json:"MaxSize,omitempty" xml:"MaxSize,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s ModifyCloudDriveServiceRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyCloudDriveServiceRequest) GoString() string {
	return s.String()
}

func (s *ModifyCloudDriveServiceRequest) GetAllowClientDisplay() *string {
	return s.AllowClientDisplay
}

func (s *ModifyCloudDriveServiceRequest) GetAutoCreateUserEnable() *string {
	return s.AutoCreateUserEnable
}

func (s *ModifyCloudDriveServiceRequest) GetAutoCreateUserMaxSize() *int64 {
	return s.AutoCreateUserMaxSize
}

func (s *ModifyCloudDriveServiceRequest) GetCdsId() *string {
	return s.CdsId
}

func (s *ModifyCloudDriveServiceRequest) GetCdsName() *string {
	return s.CdsName
}

func (s *ModifyCloudDriveServiceRequest) GetMaxSize() *int64 {
	return s.MaxSize
}

func (s *ModifyCloudDriveServiceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyCloudDriveServiceRequest) SetAllowClientDisplay(v string) *ModifyCloudDriveServiceRequest {
	s.AllowClientDisplay = &v
	return s
}

func (s *ModifyCloudDriveServiceRequest) SetAutoCreateUserEnable(v string) *ModifyCloudDriveServiceRequest {
	s.AutoCreateUserEnable = &v
	return s
}

func (s *ModifyCloudDriveServiceRequest) SetAutoCreateUserMaxSize(v int64) *ModifyCloudDriveServiceRequest {
	s.AutoCreateUserMaxSize = &v
	return s
}

func (s *ModifyCloudDriveServiceRequest) SetCdsId(v string) *ModifyCloudDriveServiceRequest {
	s.CdsId = &v
	return s
}

func (s *ModifyCloudDriveServiceRequest) SetCdsName(v string) *ModifyCloudDriveServiceRequest {
	s.CdsName = &v
	return s
}

func (s *ModifyCloudDriveServiceRequest) SetMaxSize(v int64) *ModifyCloudDriveServiceRequest {
	s.MaxSize = &v
	return s
}

func (s *ModifyCloudDriveServiceRequest) SetRegionId(v string) *ModifyCloudDriveServiceRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyCloudDriveServiceRequest) Validate() error {
	return dara.Validate(s)
}

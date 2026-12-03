// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyCloudDrivePermissionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCdsId(v string) *ModifyCloudDrivePermissionRequest
	GetCdsId() *string
	SetDownloadEndUserIds(v []*string) *ModifyCloudDrivePermissionRequest
	GetDownloadEndUserIds() []*string
	SetDownloadUploadEndUserIds(v []*string) *ModifyCloudDrivePermissionRequest
	GetDownloadUploadEndUserIds() []*string
	SetNoDownloadNoUploadEndUserIds(v []*string) *ModifyCloudDrivePermissionRequest
	GetNoDownloadNoUploadEndUserIds() []*string
	SetRegionId(v string) *ModifyCloudDrivePermissionRequest
	GetRegionId() *string
}

type ModifyCloudDrivePermissionRequest struct {
	// The ID of the enterprise cloud disk.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou+cds-60911*****
	CdsId *string `json:"CdsId,omitempty" xml:"CdsId,omitempty"`
	// The IDs of the terminal users who have only download permissions. These users can only download files from the enterprise cloud disk to on-premises devices and cannot upload files from on-premises devices to the enterprise cloud disk.
	DownloadEndUserIds []*string `json:"DownloadEndUserIds,omitempty" xml:"DownloadEndUserIds,omitempty" type:"Repeated"`
	// The IDs of the terminal users who have both upload and download permissions. These users can download files from the enterprise cloud disk to on-premises devices and upload files from on-premises devices to the enterprise cloud disk.
	DownloadUploadEndUserIds []*string `json:"DownloadUploadEndUserIds,omitempty" xml:"DownloadUploadEndUserIds,omitempty" type:"Repeated"`
	// The IDs of the terminal users who have neither upload nor download permissions. These users cannot download files from the enterprise cloud disk to on-premises devices or upload files from on-premises devices to the enterprise cloud disk.
	NoDownloadNoUploadEndUserIds []*string `json:"NoDownloadNoUploadEndUserIds,omitempty" xml:"NoDownloadNoUploadEndUserIds,omitempty" type:"Repeated"`
	// The region ID. You can call the [DescribeRegions](https://help.aliyun.com/document_detail/196646.html) operation to query the regions supported by Elastic Desktop Service.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s ModifyCloudDrivePermissionRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyCloudDrivePermissionRequest) GoString() string {
	return s.String()
}

func (s *ModifyCloudDrivePermissionRequest) GetCdsId() *string {
	return s.CdsId
}

func (s *ModifyCloudDrivePermissionRequest) GetDownloadEndUserIds() []*string {
	return s.DownloadEndUserIds
}

func (s *ModifyCloudDrivePermissionRequest) GetDownloadUploadEndUserIds() []*string {
	return s.DownloadUploadEndUserIds
}

func (s *ModifyCloudDrivePermissionRequest) GetNoDownloadNoUploadEndUserIds() []*string {
	return s.NoDownloadNoUploadEndUserIds
}

func (s *ModifyCloudDrivePermissionRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ModifyCloudDrivePermissionRequest) SetCdsId(v string) *ModifyCloudDrivePermissionRequest {
	s.CdsId = &v
	return s
}

func (s *ModifyCloudDrivePermissionRequest) SetDownloadEndUserIds(v []*string) *ModifyCloudDrivePermissionRequest {
	s.DownloadEndUserIds = v
	return s
}

func (s *ModifyCloudDrivePermissionRequest) SetDownloadUploadEndUserIds(v []*string) *ModifyCloudDrivePermissionRequest {
	s.DownloadUploadEndUserIds = v
	return s
}

func (s *ModifyCloudDrivePermissionRequest) SetNoDownloadNoUploadEndUserIds(v []*string) *ModifyCloudDrivePermissionRequest {
	s.NoDownloadNoUploadEndUserIds = v
	return s
}

func (s *ModifyCloudDrivePermissionRequest) SetRegionId(v string) *ModifyCloudDrivePermissionRequest {
	s.RegionId = &v
	return s
}

func (s *ModifyCloudDrivePermissionRequest) Validate() error {
	return dara.Validate(s)
}

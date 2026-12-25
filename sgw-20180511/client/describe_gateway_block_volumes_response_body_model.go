// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayBlockVolumesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetBlockVolumes(v *DescribeGatewayBlockVolumesResponseBodyBlockVolumes) *DescribeGatewayBlockVolumesResponseBody
	GetBlockVolumes() *DescribeGatewayBlockVolumesResponseBodyBlockVolumes
	SetCode(v string) *DescribeGatewayBlockVolumesResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeGatewayBlockVolumesResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeGatewayBlockVolumesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeGatewayBlockVolumesResponseBody
	GetSuccess() *bool
}

type DescribeGatewayBlockVolumesResponseBody struct {
	BlockVolumes *DescribeGatewayBlockVolumesResponseBodyBlockVolumes `json:"BlockVolumes,omitempty" xml:"BlockVolumes,omitempty" type:"Struct"`
	// The status code. A status code of 200 indicates that the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The description of the request result.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 787D4AD4-5536-4C36-9FB0-D74C0554D344
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeGatewayBlockVolumesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayBlockVolumesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeGatewayBlockVolumesResponseBody) GetBlockVolumes() *DescribeGatewayBlockVolumesResponseBodyBlockVolumes {
	return s.BlockVolumes
}

func (s *DescribeGatewayBlockVolumesResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeGatewayBlockVolumesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeGatewayBlockVolumesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeGatewayBlockVolumesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeGatewayBlockVolumesResponseBody) SetBlockVolumes(v *DescribeGatewayBlockVolumesResponseBodyBlockVolumes) *DescribeGatewayBlockVolumesResponseBody {
	s.BlockVolumes = v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBody) SetCode(v string) *DescribeGatewayBlockVolumesResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBody) SetMessage(v string) *DescribeGatewayBlockVolumesResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBody) SetRequestId(v string) *DescribeGatewayBlockVolumesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBody) SetSuccess(v bool) *DescribeGatewayBlockVolumesResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBody) Validate() error {
	if s.BlockVolumes != nil {
		if err := s.BlockVolumes.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeGatewayBlockVolumesResponseBodyBlockVolumes struct {
	BlockVolume []*DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume `json:"BlockVolume,omitempty" xml:"BlockVolume,omitempty" type:"Repeated"`
}

func (s DescribeGatewayBlockVolumesResponseBodyBlockVolumes) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayBlockVolumesResponseBodyBlockVolumes) GoString() string {
	return s.String()
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumes) GetBlockVolume() []*DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	return s.BlockVolume
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumes) SetBlockVolume(v []*DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) *DescribeGatewayBlockVolumesResponseBodyBlockVolumes {
	s.BlockVolume = v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumes) Validate() error {
	if s.BlockVolume != nil {
		for _, item := range s.BlockVolume {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume struct {
	Address           *string `json:"Address,omitempty" xml:"Address,omitempty"`
	CacheMode         *string `json:"CacheMode,omitempty" xml:"CacheMode,omitempty"`
	ChapEnabled       *bool   `json:"ChapEnabled,omitempty" xml:"ChapEnabled,omitempty"`
	ChapInUser        *string `json:"ChapInUser,omitempty" xml:"ChapInUser,omitempty"`
	ChunkSize         *int32  `json:"ChunkSize,omitempty" xml:"ChunkSize,omitempty"`
	DiskId            *string `json:"DiskId,omitempty" xml:"DiskId,omitempty"`
	DiskType          *string `json:"DiskType,omitempty" xml:"DiskType,omitempty"`
	Enabled           *bool   `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	IndexId           *string `json:"IndexId,omitempty" xml:"IndexId,omitempty"`
	LocalPath         *string `json:"LocalPath,omitempty" xml:"LocalPath,omitempty"`
	LunId             *int32  `json:"LunId,omitempty" xml:"LunId,omitempty"`
	Name              *string `json:"Name,omitempty" xml:"Name,omitempty"`
	OssBucketName     *string `json:"OssBucketName,omitempty" xml:"OssBucketName,omitempty"`
	OssBucketRegionId *string `json:"OssBucketRegionId,omitempty" xml:"OssBucketRegionId,omitempty"`
	OssBucketSsl      *bool   `json:"OssBucketSsl,omitempty" xml:"OssBucketSsl,omitempty"`
	OssEndpoint       *string `json:"OssEndpoint,omitempty" xml:"OssEndpoint,omitempty"`
	Port              *int32  `json:"Port,omitempty" xml:"Port,omitempty"`
	Protocol          *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
	Size              *int64  `json:"Size,omitempty" xml:"Size,omitempty"`
	State             *string `json:"State,omitempty" xml:"State,omitempty"`
	Status            *int32  `json:"Status,omitempty" xml:"Status,omitempty"`
	Target            *string `json:"Target,omitempty" xml:"Target,omitempty"`
	TotalDownload     *int64  `json:"TotalDownload,omitempty" xml:"TotalDownload,omitempty"`
	TotalUpload       *int64  `json:"TotalUpload,omitempty" xml:"TotalUpload,omitempty"`
	VolumeState       *int32  `json:"VolumeState,omitempty" xml:"VolumeState,omitempty"`
}

func (s DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GoString() string {
	return s.String()
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetAddress() *string {
	return s.Address
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetCacheMode() *string {
	return s.CacheMode
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetChapEnabled() *bool {
	return s.ChapEnabled
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetChapInUser() *string {
	return s.ChapInUser
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetChunkSize() *int32 {
	return s.ChunkSize
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetDiskId() *string {
	return s.DiskId
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetDiskType() *string {
	return s.DiskType
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetEnabled() *bool {
	return s.Enabled
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetIndexId() *string {
	return s.IndexId
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetLocalPath() *string {
	return s.LocalPath
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetLunId() *int32 {
	return s.LunId
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetName() *string {
	return s.Name
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetOssBucketName() *string {
	return s.OssBucketName
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetOssBucketRegionId() *string {
	return s.OssBucketRegionId
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetOssBucketSsl() *bool {
	return s.OssBucketSsl
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetOssEndpoint() *string {
	return s.OssEndpoint
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetPort() *int32 {
	return s.Port
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetProtocol() *string {
	return s.Protocol
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetSize() *int64 {
	return s.Size
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetState() *string {
	return s.State
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetStatus() *int32 {
	return s.Status
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetTarget() *string {
	return s.Target
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetTotalDownload() *int64 {
	return s.TotalDownload
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetTotalUpload() *int64 {
	return s.TotalUpload
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) GetVolumeState() *int32 {
	return s.VolumeState
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetAddress(v string) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.Address = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetCacheMode(v string) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.CacheMode = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetChapEnabled(v bool) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.ChapEnabled = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetChapInUser(v string) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.ChapInUser = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetChunkSize(v int32) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.ChunkSize = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetDiskId(v string) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.DiskId = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetDiskType(v string) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.DiskType = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetEnabled(v bool) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.Enabled = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetIndexId(v string) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.IndexId = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetLocalPath(v string) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.LocalPath = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetLunId(v int32) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.LunId = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetName(v string) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.Name = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetOssBucketName(v string) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.OssBucketName = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetOssBucketRegionId(v string) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.OssBucketRegionId = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetOssBucketSsl(v bool) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.OssBucketSsl = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetOssEndpoint(v string) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.OssEndpoint = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetPort(v int32) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.Port = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetProtocol(v string) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.Protocol = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetSize(v int64) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.Size = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetState(v string) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.State = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetStatus(v int32) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.Status = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetTarget(v string) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.Target = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetTotalDownload(v int64) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.TotalDownload = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetTotalUpload(v int64) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.TotalUpload = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) SetVolumeState(v int32) *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume {
	s.VolumeState = &v
	return s
}

func (s *DescribeGatewayBlockVolumesResponseBodyBlockVolumesBlockVolume) Validate() error {
	return dara.Validate(s)
}

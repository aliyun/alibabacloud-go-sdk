// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGatewayBlockVolumeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCacheMode(v string) *CreateGatewayBlockVolumeRequest
	GetCacheMode() *string
	SetChapEnabled(v bool) *CreateGatewayBlockVolumeRequest
	GetChapEnabled() *bool
	SetChapInPassword(v string) *CreateGatewayBlockVolumeRequest
	GetChapInPassword() *string
	SetChapInUser(v string) *CreateGatewayBlockVolumeRequest
	GetChapInUser() *string
	SetChunkSize(v int32) *CreateGatewayBlockVolumeRequest
	GetChunkSize() *int32
	SetGatewayId(v string) *CreateGatewayBlockVolumeRequest
	GetGatewayId() *string
	SetLocalFilePath(v string) *CreateGatewayBlockVolumeRequest
	GetLocalFilePath() *string
	SetName(v string) *CreateGatewayBlockVolumeRequest
	GetName() *string
	SetOssBucketName(v string) *CreateGatewayBlockVolumeRequest
	GetOssBucketName() *string
	SetOssBucketRegionId(v string) *CreateGatewayBlockVolumeRequest
	GetOssBucketRegionId() *string
	SetOssBucketSsl(v bool) *CreateGatewayBlockVolumeRequest
	GetOssBucketSsl() *bool
	SetOssEndpoint(v string) *CreateGatewayBlockVolumeRequest
	GetOssEndpoint() *string
	SetRecovery(v bool) *CreateGatewayBlockVolumeRequest
	GetRecovery() *bool
	SetSecurityToken(v string) *CreateGatewayBlockVolumeRequest
	GetSecurityToken() *string
	SetSize(v int64) *CreateGatewayBlockVolumeRequest
	GetSize() *int64
	SetVolumeProtocol(v string) *CreateGatewayBlockVolumeRequest
	GetVolumeProtocol() *string
}

type CreateGatewayBlockVolumeRequest struct {
	// The cache mode of the block volume. Default value: Cache. Valid values:
	//
	// - Cache: cache mode.
	//
	// - WriteThrough: write-through mode.
	//
	// >
	//
	// > - This parameter is required.
	//
	// > - In cache mode, read and write operations preferentially access the local cache of the gateway. In write-through mode, read and write operations directly access the OSS bucket in the cloud. In most cases, the cache mode provides better read and write performance.
	//
	// example:
	//
	// Cache
	CacheMode *string `json:"CacheMode,omitempty" xml:"CacheMode,omitempty"`
	// Specifies whether to enable Challenge-Handshake Authentication Protocol (CHAP) authentication for iSCSI access to the block volume. Currently, only CHAP inbound authentication is supported.
	//
	// Default value: false.
	//
	// example:
	//
	// false
	ChapEnabled *bool `json:"ChapEnabled,omitempty" xml:"ChapEnabled,omitempty"`
	// The password for inbound authentication when CHAP authentication is enabled for iSCSI access to the block volume. The password must be 12 to 16 characters in length, and can contain letters, digits, and the following special characters: !, @, #, $, %, ^, &amp;, and *.
	//
	// > This parameter does not take effect if CHAP authentication is disabled.
	//
	// example:
	//
	// chapInPassword
	ChapInPassword *string `json:"ChapInPassword,omitempty" xml:"ChapInPassword,omitempty"`
	// The username for inbound authentication when CHAP authentication is enabled for iSCSI access to the block volume. The username must be 1 to 32 characters in length, and can contain letters and digits.
	//
	// > This parameter does not take effect if CHAP authentication is disabled.
	//
	// example:
	//
	// chapInUser
	ChapInUser *string `json:"ChapInUser,omitempty" xml:"ChapInUser,omitempty"`
	// The storage allocation unit of the block volume. This is the minimum allocation unit of the block volume. For optimal storage efficiency, we recommend that you set this parameter to the same value as the storage allocation unit of your application. Unit: bytes. Valid values:
	//
	// - 8192
	//
	// - 16384
	//
	// - 32768
	//
	// - 65536
	//
	// - 131072
	//
	// Default value: 32768.
	//
	// > This parameter does not take effect if recovery is enabled.
	//
	// example:
	//
	// 32768
	ChunkSize *int32 `json:"ChunkSize,omitempty" xml:"ChunkSize,omitempty"`
	// The ID of the gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-000dt67z4ijngqvh1***
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// The internal device name of the cache disk used by the block volume. You can obtain the name by calling the DescribeGatewayCaches operation.
	//
	// >
	//
	// > - If CacheMode is set to Cache, LocalFilePath is required.
	//
	// > - If CacheMode is set to WriteThrough, this parameter does not take effect.
	//
	// example:
	//
	// /dev/vdb
	LocalFilePath *string `json:"LocalFilePath,omitempty" xml:"LocalFilePath,omitempty"`
	// The name of the block volume. The name must be 1 to 32 characters in length, and can contain lowercase letters and digits. It must start with a lowercase letter.
	//
	// This parameter is required.
	//
	// example:
	//
	// name
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The name of the OSS bucket that corresponds to the block volume.
	//
	// > Block volumes do not support OSS buckets with the back-to-origin feature.
	//
	// This parameter is required.
	//
	// example:
	//
	// bucketName
	OssBucketName *string `json:"OssBucketName,omitempty" xml:"OssBucketName,omitempty"`
	// The ID of the region where the OSS bucket that corresponds to the block volume is located.
	//
	// example:
	//
	// cn-hangzhou
	OssBucketRegionId *string `json:"OssBucketRegionId,omitempty" xml:"OssBucketRegionId,omitempty"`
	// Specifies whether to enable SSL access to the OSS bucket for the block volume.
	//
	// Default value: true.
	//
	// example:
	//
	// true
	OssBucketSsl *bool `json:"OssBucketSsl,omitempty" xml:"OssBucketSsl,omitempty"`
	// The endpoint of the region where the OSS bucket that corresponds to the block volume is located.
	//
	// > Endpoints are classified into internal endpoints and public endpoints. If the OSS bucket and the gateway are in the same region, we recommend that you use an internal endpoint, such as oss-cn-shanghai-internal.aliyuncs.com.
	//
	// This parameter is required.
	//
	// example:
	//
	// oss-cn-shanghai-internal.aliyuncs.com
	OssEndpoint *string `json:"OssEndpoint,omitempty" xml:"OssEndpoint,omitempty"`
	// Specifies whether to enable recovery for the block volume. If recovery is enabled and the OSS bucket was previously used as cloud storage for a block volume, the gateway attempts to use the metadata set in the bucket to recover the block volume.
	//
	// Default value: false. A new block volume is created by using the OSS bucket.
	//
	// example:
	//
	// false
	Recovery      *bool   `json:"Recovery,omitempty" xml:"Recovery,omitempty"`
	SecurityToken *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// The capacity of the block volume. Unit: GB. Valid values:
	//
	// 1 to 262144.
	//
	// Default value: 100.
	//
	// > This parameter does not take effect if recovery is enabled.
	//
	// example:
	//
	// 100
	Size *int64 `json:"Size,omitempty" xml:"Size,omitempty"`
	// The protocol of the block volume. Valid value: iSCSI.
	//
	// This parameter is required.
	//
	// example:
	//
	// iSCSI
	VolumeProtocol *string `json:"VolumeProtocol,omitempty" xml:"VolumeProtocol,omitempty"`
}

func (s CreateGatewayBlockVolumeRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayBlockVolumeRequest) GoString() string {
	return s.String()
}

func (s *CreateGatewayBlockVolumeRequest) GetCacheMode() *string {
	return s.CacheMode
}

func (s *CreateGatewayBlockVolumeRequest) GetChapEnabled() *bool {
	return s.ChapEnabled
}

func (s *CreateGatewayBlockVolumeRequest) GetChapInPassword() *string {
	return s.ChapInPassword
}

func (s *CreateGatewayBlockVolumeRequest) GetChapInUser() *string {
	return s.ChapInUser
}

func (s *CreateGatewayBlockVolumeRequest) GetChunkSize() *int32 {
	return s.ChunkSize
}

func (s *CreateGatewayBlockVolumeRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *CreateGatewayBlockVolumeRequest) GetLocalFilePath() *string {
	return s.LocalFilePath
}

func (s *CreateGatewayBlockVolumeRequest) GetName() *string {
	return s.Name
}

func (s *CreateGatewayBlockVolumeRequest) GetOssBucketName() *string {
	return s.OssBucketName
}

func (s *CreateGatewayBlockVolumeRequest) GetOssBucketRegionId() *string {
	return s.OssBucketRegionId
}

func (s *CreateGatewayBlockVolumeRequest) GetOssBucketSsl() *bool {
	return s.OssBucketSsl
}

func (s *CreateGatewayBlockVolumeRequest) GetOssEndpoint() *string {
	return s.OssEndpoint
}

func (s *CreateGatewayBlockVolumeRequest) GetRecovery() *bool {
	return s.Recovery
}

func (s *CreateGatewayBlockVolumeRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *CreateGatewayBlockVolumeRequest) GetSize() *int64 {
	return s.Size
}

func (s *CreateGatewayBlockVolumeRequest) GetVolumeProtocol() *string {
	return s.VolumeProtocol
}

func (s *CreateGatewayBlockVolumeRequest) SetCacheMode(v string) *CreateGatewayBlockVolumeRequest {
	s.CacheMode = &v
	return s
}

func (s *CreateGatewayBlockVolumeRequest) SetChapEnabled(v bool) *CreateGatewayBlockVolumeRequest {
	s.ChapEnabled = &v
	return s
}

func (s *CreateGatewayBlockVolumeRequest) SetChapInPassword(v string) *CreateGatewayBlockVolumeRequest {
	s.ChapInPassword = &v
	return s
}

func (s *CreateGatewayBlockVolumeRequest) SetChapInUser(v string) *CreateGatewayBlockVolumeRequest {
	s.ChapInUser = &v
	return s
}

func (s *CreateGatewayBlockVolumeRequest) SetChunkSize(v int32) *CreateGatewayBlockVolumeRequest {
	s.ChunkSize = &v
	return s
}

func (s *CreateGatewayBlockVolumeRequest) SetGatewayId(v string) *CreateGatewayBlockVolumeRequest {
	s.GatewayId = &v
	return s
}

func (s *CreateGatewayBlockVolumeRequest) SetLocalFilePath(v string) *CreateGatewayBlockVolumeRequest {
	s.LocalFilePath = &v
	return s
}

func (s *CreateGatewayBlockVolumeRequest) SetName(v string) *CreateGatewayBlockVolumeRequest {
	s.Name = &v
	return s
}

func (s *CreateGatewayBlockVolumeRequest) SetOssBucketName(v string) *CreateGatewayBlockVolumeRequest {
	s.OssBucketName = &v
	return s
}

func (s *CreateGatewayBlockVolumeRequest) SetOssBucketRegionId(v string) *CreateGatewayBlockVolumeRequest {
	s.OssBucketRegionId = &v
	return s
}

func (s *CreateGatewayBlockVolumeRequest) SetOssBucketSsl(v bool) *CreateGatewayBlockVolumeRequest {
	s.OssBucketSsl = &v
	return s
}

func (s *CreateGatewayBlockVolumeRequest) SetOssEndpoint(v string) *CreateGatewayBlockVolumeRequest {
	s.OssEndpoint = &v
	return s
}

func (s *CreateGatewayBlockVolumeRequest) SetRecovery(v bool) *CreateGatewayBlockVolumeRequest {
	s.Recovery = &v
	return s
}

func (s *CreateGatewayBlockVolumeRequest) SetSecurityToken(v string) *CreateGatewayBlockVolumeRequest {
	s.SecurityToken = &v
	return s
}

func (s *CreateGatewayBlockVolumeRequest) SetSize(v int64) *CreateGatewayBlockVolumeRequest {
	s.Size = &v
	return s
}

func (s *CreateGatewayBlockVolumeRequest) SetVolumeProtocol(v string) *CreateGatewayBlockVolumeRequest {
	s.VolumeProtocol = &v
	return s
}

func (s *CreateGatewayBlockVolumeRequest) Validate() error {
	return dara.Validate(s)
}

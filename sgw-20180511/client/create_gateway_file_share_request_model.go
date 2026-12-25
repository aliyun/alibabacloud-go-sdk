// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGatewayFileShareRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessBasedEnumeration(v bool) *CreateGatewayFileShareRequest
	GetAccessBasedEnumeration() *bool
	SetBackendLimit(v int32) *CreateGatewayFileShareRequest
	GetBackendLimit() *int32
	SetBindIPAddr(v string) *CreateGatewayFileShareRequest
	GetBindIPAddr() *string
	SetBrowsable(v bool) *CreateGatewayFileShareRequest
	GetBrowsable() *bool
	SetBucketInfos(v []*CreateGatewayFileShareRequestBucketInfos) *CreateGatewayFileShareRequest
	GetBucketInfos() []*CreateGatewayFileShareRequestBucketInfos
	SetBucketStub(v bool) *CreateGatewayFileShareRequest
	GetBucketStub() *bool
	SetBypassCacheRead(v bool) *CreateGatewayFileShareRequest
	GetBypassCacheRead() *bool
	SetCacheMode(v string) *CreateGatewayFileShareRequest
	GetCacheMode() *string
	SetClientSideCmk(v string) *CreateGatewayFileShareRequest
	GetClientSideCmk() *string
	SetClientSideEncryption(v bool) *CreateGatewayFileShareRequest
	GetClientSideEncryption() *bool
	SetDirectIO(v bool) *CreateGatewayFileShareRequest
	GetDirectIO() *bool
	SetDownloadLimit(v int32) *CreateGatewayFileShareRequest
	GetDownloadLimit() *int32
	SetFastReclaim(v bool) *CreateGatewayFileShareRequest
	GetFastReclaim() *bool
	SetFrontendLimit(v int32) *CreateGatewayFileShareRequest
	GetFrontendLimit() *int32
	SetGatewayId(v string) *CreateGatewayFileShareRequest
	GetGatewayId() *string
	SetIgnoreDelete(v bool) *CreateGatewayFileShareRequest
	GetIgnoreDelete() *bool
	SetInPlace(v bool) *CreateGatewayFileShareRequest
	GetInPlace() *bool
	SetKmsRotatePeriod(v int64) *CreateGatewayFileShareRequest
	GetKmsRotatePeriod() *int64
	SetLagPeriod(v int64) *CreateGatewayFileShareRequest
	GetLagPeriod() *int64
	SetLocalFilePath(v string) *CreateGatewayFileShareRequest
	GetLocalFilePath() *string
	SetName(v string) *CreateGatewayFileShareRequest
	GetName() *string
	SetNfsV4Optimization(v bool) *CreateGatewayFileShareRequest
	GetNfsV4Optimization() *bool
	SetOssBucketName(v string) *CreateGatewayFileShareRequest
	GetOssBucketName() *string
	SetOssBucketRegionId(v string) *CreateGatewayFileShareRequest
	GetOssBucketRegionId() *string
	SetOssBucketSsl(v bool) *CreateGatewayFileShareRequest
	GetOssBucketSsl() *bool
	SetOssEndpoint(v string) *CreateGatewayFileShareRequest
	GetOssEndpoint() *string
	SetPartialSyncPaths(v string) *CreateGatewayFileShareRequest
	GetPartialSyncPaths() *string
	SetPathPrefix(v string) *CreateGatewayFileShareRequest
	GetPathPrefix() *string
	SetPollingInterval(v int32) *CreateGatewayFileShareRequest
	GetPollingInterval() *int32
	SetReadOnlyClientList(v string) *CreateGatewayFileShareRequest
	GetReadOnlyClientList() *string
	SetReadOnlyUserList(v string) *CreateGatewayFileShareRequest
	GetReadOnlyUserList() *string
	SetReadWriteClientList(v string) *CreateGatewayFileShareRequest
	GetReadWriteClientList() *string
	SetReadWriteUserList(v string) *CreateGatewayFileShareRequest
	GetReadWriteUserList() *string
	SetRemoteSync(v bool) *CreateGatewayFileShareRequest
	GetRemoteSync() *bool
	SetRemoteSyncDownload(v bool) *CreateGatewayFileShareRequest
	GetRemoteSyncDownload() *bool
	SetSecurityToken(v string) *CreateGatewayFileShareRequest
	GetSecurityToken() *string
	SetServerSideAlgorithm(v string) *CreateGatewayFileShareRequest
	GetServerSideAlgorithm() *string
	SetServerSideCmk(v string) *CreateGatewayFileShareRequest
	GetServerSideCmk() *string
	SetServerSideEncryption(v bool) *CreateGatewayFileShareRequest
	GetServerSideEncryption() *bool
	SetShareProtocol(v string) *CreateGatewayFileShareRequest
	GetShareProtocol() *string
	SetSquash(v string) *CreateGatewayFileShareRequest
	GetSquash() *string
	SetSupportArchive(v bool) *CreateGatewayFileShareRequest
	GetSupportArchive() *bool
	SetTransferAcceleration(v bool) *CreateGatewayFileShareRequest
	GetTransferAcceleration() *bool
	SetWindowsAcl(v bool) *CreateGatewayFileShareRequest
	GetWindowsAcl() *bool
}

type CreateGatewayFileShareRequest struct {
	// Specifies whether Windows access-based enumeration (ABE) is enabled for the file share over the SMB protocol. This feature takes effect only when the WindowsAcl parameter is set to true. Valid values:
	//
	// - false (default): no
	//
	// - true: yes
	//
	// > This parameter is supported by gateways of version 1.0.45 or later.
	//
	// example:
	//
	// false
	AccessBasedEnumeration *bool `json:"AccessBasedEnumeration,omitempty" xml:"AccessBasedEnumeration,omitempty"`
	// The maximum upload speed of the file share. Unit: MB/s. Valid values: 0 to 1280. Default value: 0, which indicates no limit.
	//
	// > If the maximum write speed is limited, the maximum upload speed cannot be less than the maximum write speed.
	//
	// example:
	//
	// 1234
	BackendLimit *int32 `json:"BackendLimit,omitempty" xml:"BackendLimit,omitempty"`
	// The virtual mount IP address bound to the share. This parameter is used only for high-availability gateways.
	//
	// example:
	//
	// 192.168.0.10
	BindIPAddr *string `json:"BindIPAddr,omitempty" xml:"BindIPAddr,omitempty"`
	// Specifies whether the file share is browsable over the SMB protocol, which means whether it can be discovered in Network Neighborhood. Valid values:
	//
	// - true (default): yes
	//
	// - false: no
	//
	// >
	//
	// > - This parameter is invalid for the NFS protocol.
	//
	// example:
	//
	// true
	Browsable *bool `json:"Browsable,omitempty" xml:"Browsable,omitempty"`
	// **[Deprecated]*	- This parameter is deprecated.
	BucketInfos []*CreateGatewayFileShareRequestBucketInfos `json:"BucketInfos,omitempty" xml:"BucketInfos,omitempty" type:"Repeated"`
	// Specifies whether to enable multi-bucket aggregation. A value of false indicates that multi-bucket aggregation is disabled.
	//
	// example:
	//
	// false
	BucketStub *bool `json:"BucketStub,omitempty" xml:"BucketStub,omitempty"`
	// Specifies whether to read data directly from OSS. Valid values:
	//
	// - true: yes
	//
	// - false (default): no
	//
	// example:
	//
	// false
	BypassCacheRead *bool `json:"BypassCacheRead,omitempty" xml:"BypassCacheRead,omitempty"`
	// The cache mode of the file share. Valid values:
	//
	// - Cache: cache mode
	//
	// - Sync: replication mode
	//
	// example:
	//
	// Cache
	CacheMode *string `json:"CacheMode,omitempty" xml:"CacheMode,omitempty"`
	// **[Deprecated]*	- This parameter is deprecated.
	//
	// example:
	//
	// xxxxx
	ClientSideCmk *string `json:"ClientSideCmk,omitempty" xml:"ClientSideCmk,omitempty"`
	// **[Deprecated]*	- This parameter is deprecated.
	//
	// example:
	//
	// false
	ClientSideEncryption *bool `json:"ClientSideEncryption,omitempty" xml:"ClientSideEncryption,omitempty"`
	// **[Deprecated]*	- This parameter is deprecated.
	//
	// example:
	//
	// false
	DirectIO *bool `json:"DirectIO,omitempty" xml:"DirectIO,omitempty"`
	// The maximum download speed of the file share. Unit: MB/s. Valid values: 0 to 1280. A value of 0 indicates no limit.
	//
	// >- This parameter can be configured only in replication mode when file data download is enabled. - This parameter takes effect only when reverse synchronization is enabled for the file share or the file share is added to an express synchronization group. - This parameter is supported by gateways of version 1.3.0 or later.
	//
	// example:
	//
	// 0
	DownloadLimit *int32 `json:"DownloadLimit,omitempty" xml:"DownloadLimit,omitempty"`
	// Specifies whether upload optimization is enabled for the file share. This feature is suitable for scenarios where data is used for pure backup to the cloud. Valid values:
	//
	// - false (default): no
	//
	// - true: yes
	//
	// > This parameter is supported by gateways of version 1.0.39 or later.
	//
	// example:
	//
	// false
	FastReclaim *bool `json:"FastReclaim,omitempty" xml:"FastReclaim,omitempty"`
	// The maximum write speed of the file share. Unit: MB/s. Valid values: 0 to 1280. Default value: 0, which indicates no limit.
	//
	// example:
	//
	// 1234
	FrontendLimit *int32 `json:"FrontendLimit,omitempty" xml:"FrontendLimit,omitempty"`
	// The gateway ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-000eg44nmxbsfwbvq***
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// Specifies whether delete operations are ignored for the file share. If this feature is enabled, deleting a file on the gateway does not delete the corresponding file in OSS. Valid values:
	//
	// - false (default): no
	//
	// - true: yes
	//
	// > This parameter is supported by gateways of version 1.0.40 or later.
	//
	// example:
	//
	// false
	IgnoreDelete *bool `json:"IgnoreDelete,omitempty" xml:"IgnoreDelete,omitempty"`
	// **[Deprecated]*	- This parameter is deprecated. Do not set this parameter.
	//
	// example:
	//
	// false
	InPlace *bool `json:"InPlace,omitempty" xml:"InPlace,omitempty"`
	// **[Deprecated]*	- This parameter is deprecated.
	//
	// example:
	//
	// 0
	KmsRotatePeriod *int64 `json:"KmsRotatePeriod,omitempty" xml:"KmsRotatePeriod,omitempty"`
	// The synchronization latency, which is the delay for synchronizing data from the local cache of the gateway to OSS. Unit: seconds. Valid values: 5 to 120. Default value: 5.
	//
	// > This parameter is supported by gateways of version 1.0.40 or later.
	//
	// example:
	//
	// 5
	LagPeriod *int64 `json:"LagPeriod,omitempty" xml:"LagPeriod,omitempty"`
	// The internal device name of the cache disk used by the file share. You can call the DescribeGatewayCaches operation to obtain the device name.
	//
	// This parameter is required.
	//
	// example:
	//
	// /dev/vdb
	LocalFilePath *string `json:"LocalFilePath,omitempty" xml:"LocalFilePath,omitempty"`
	// The name of the file share. The name must be 1 to 255 characters in length and can contain uppercase and lowercase letters, digits, periods (.), underscores (_), and hyphens (-).
	//
	// This parameter is required.
	//
	// example:
	//
	// alex***
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Specifies whether NFS v4 optimization is enabled for the file share over the NFS protocol to improve the efficiency of mounting and uploading. Valid values:
	//
	// - false (default): no
	//
	// - true: yes
	//
	// > After this feature is enabled, mounting over NFS v3 is not supported. This parameter is supported by gateways of version 1.2.0 or later.
	//
	// example:
	//
	// false
	NfsV4Optimization *bool `json:"NfsV4Optimization,omitempty" xml:"NfsV4Optimization,omitempty"`
	// The name of the OSS bucket that corresponds to the file share.
	//
	// >
	//
	// > - File shares do not support OSS buckets of the Cold Archive storage class or OSS buckets that have the back-to-origin feature enabled.
	//
	// > - If the multi-bucket aggregation feature is enabled, separate multiple bucket names with commas (,).
	//
	// This parameter is required.
	//
	// example:
	//
	// testbucket
	OssBucketName *string `json:"OssBucketName,omitempty" xml:"OssBucketName,omitempty"`
	// The region where the OSS bucket that corresponds to the file share is located.
	//
	// >
	//
	// > - If the gateway version is 2.0.0 or later and this parameter is correctly specified, the gateway uses the OSS v4 signature algorithm to access data in the OSS bucket.
	//
	// > - If the gateway version is earlier than 2.0.0 or this parameter is not correctly specified, the gateway uses the OSS v1 signature algorithm to access data in the OSS bucket.
	//
	// example:
	//
	// cn-hangzhou
	OssBucketRegionId *string `json:"OssBucketRegionId,omitempty" xml:"OssBucketRegionId,omitempty"`
	// Specifies whether SSL access to the OSS bucket is enabled for the file share. Valid values:
	//
	// - true (default): yes
	//
	// - false: no
	//
	// example:
	//
	// true
	OssBucketSsl *bool `json:"OssBucketSsl,omitempty" xml:"OssBucketSsl,omitempty"`
	// The endpoint of the region where the OSS bucket that corresponds to the file share is located.
	//
	// > You can use an internal network or public endpoint. If the OSS bucket and the gateway are in the same region, use an internal network endpoint, such as oss-cn-hangzhou-internal.aliyuncs.com.
	//
	// This parameter is required.
	//
	// example:
	//
	// oss-cn-hangzhou-internal.aliyuncs.com
	OssEndpoint *string `json:"OssEndpoint,omitempty" xml:"OssEndpoint,omitempty"`
	// The collection of directory paths that use replication mode. Only the specified directories use replication mode.
	//
	// > To configure this parameter, contact Alibaba Cloud to apply for whitelist access.
	//
	// example:
	//
	// test1
	PartialSyncPaths *string `json:"PartialSyncPaths,omitempty" xml:"PartialSyncPaths,omitempty"`
	// The subdirectory path in the OSS bucket that corresponds to the file share. If this parameter is left empty, the root directory of the bucket is used.
	//
	// example:
	//
	// test1
	PathPrefix *string `json:"PathPrefix,omitempty" xml:"PathPrefix,omitempty"`
	// The reverse synchronization interval for the file share. Valid values: 15 to 36000.
	//
	// > If replication mode and reverse synchronization with file data download are enabled, the valid values are 3600 to 36000.
	//
	// example:
	//
	// 4500
	PollingInterval *int32 `json:"PollingInterval,omitempty" xml:"PollingInterval,omitempty"`
	// The list of clients that have read-only permissions on the file share over the NFS protocol. You can specify IP addresses or IP address ranges. Separate multiple clients with commas (,).
	//
	// example:
	//
	// 12.12.12.12
	ReadOnlyClientList *string `json:"ReadOnlyClientList,omitempty" xml:"ReadOnlyClientList,omitempty"`
	// The list of users who have read-only permissions on the file share over the SMB protocol. Separate multiple users with commas (,).
	//
	// >
	//
	// > - This parameter is invalid for the NFS protocol.
	//
	// example:
	//
	// userA，userB
	ReadOnlyUserList *string `json:"ReadOnlyUserList,omitempty" xml:"ReadOnlyUserList,omitempty"`
	// The list of clients that have read and write permissions on the file share over the NFS protocol. You can specify IP addresses or IP address ranges. Separate multiple clients with commas (,).
	//
	// example:
	//
	// 12.12.12.12
	ReadWriteClientList *string `json:"ReadWriteClientList,omitempty" xml:"ReadWriteClientList,omitempty"`
	// The list of users who have read and write permissions on the file share over the SMB protocol. Separate multiple users with commas (,).
	//
	// >
	//
	// > - This parameter is invalid for the NFS protocol.
	//
	// example:
	//
	// user1，user2
	ReadWriteUserList *string `json:"ReadWriteUserList,omitempty" xml:"ReadWriteUserList,omitempty"`
	// Specifies whether reverse synchronization is enabled for the file share. Valid values:
	//
	// - false (default): no
	//
	// - true: yes
	//
	// example:
	//
	// false
	RemoteSync *bool `json:"RemoteSync,omitempty" xml:"RemoteSync,omitempty"`
	// Specifies whether to download file data in replication mode. Valid values:
	//
	// - false (default): no
	//
	// - true: yes
	//
	// > This parameter takes effect only when reverse synchronization is enabled for the share or the share is added to an express synchronization group.
	//
	// example:
	//
	// false
	RemoteSyncDownload *bool   `json:"RemoteSyncDownload,omitempty" xml:"RemoteSyncDownload,omitempty"`
	SecurityToken      *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// **[Deprecated]*	- This parameter is deprecated.
	//
	// example:
	//
	// AES256
	ServerSideAlgorithm *string `json:"ServerSideAlgorithm,omitempty" xml:"ServerSideAlgorithm,omitempty"`
	// **[Deprecated]*	- This parameter is deprecated.
	//
	// example:
	//
	// xxxxx
	ServerSideCmk *string `json:"ServerSideCmk,omitempty" xml:"ServerSideCmk,omitempty"`
	// **[Deprecated]*	- This parameter is deprecated.
	//
	// example:
	//
	// false
	ServerSideEncryption *bool `json:"ServerSideEncryption,omitempty" xml:"ServerSideEncryption,omitempty"`
	// The file share protocol. Valid values:
	//
	// - NFS
	//
	// - SMB
	//
	// This parameter is required.
	//
	// example:
	//
	// NFS
	ShareProtocol *string `json:"ShareProtocol,omitempty" xml:"ShareProtocol,omitempty"`
	// The user mapping for the file share over the NFS protocol. Valid values:
	//
	// - none (default)
	//
	// - root_squash
	//
	// - all_squash
	//
	// - all_anonymous
	//
	// example:
	//
	// none
	Squash *string `json:"Squash,omitempty" xml:"Squash,omitempty"`
	// **[Deprecated]*	- This parameter is deprecated. Do not set this parameter.
	//
	// example:
	//
	// false
	SupportArchive *bool `json:"SupportArchive,omitempty" xml:"SupportArchive,omitempty"`
	// Specifies whether the transfer acceleration feature is enabled for the file share. This feature requires that transfer acceleration is enabled for the corresponding OSS bucket.
	//
	// > This parameter is supported by gateways of version 1.3.0 or later.
	//
	// example:
	//
	// false
	TransferAcceleration *bool `json:"TransferAcceleration,omitempty" xml:"TransferAcceleration,omitempty"`
	// Specifies whether permission control by using Windows access control lists (ACLs) is enabled for the file share over the SMB protocol. This feature requires an Active Directory (AD) domain. Valid values:
	//
	// - false (default): no
	//
	// - true: yes
	//
	// > This parameter is supported by gateways of version 1.0.45 or later.
	//
	// example:
	//
	// false
	WindowsAcl *bool `json:"WindowsAcl,omitempty" xml:"WindowsAcl,omitempty"`
}

func (s CreateGatewayFileShareRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayFileShareRequest) GoString() string {
	return s.String()
}

func (s *CreateGatewayFileShareRequest) GetAccessBasedEnumeration() *bool {
	return s.AccessBasedEnumeration
}

func (s *CreateGatewayFileShareRequest) GetBackendLimit() *int32 {
	return s.BackendLimit
}

func (s *CreateGatewayFileShareRequest) GetBindIPAddr() *string {
	return s.BindIPAddr
}

func (s *CreateGatewayFileShareRequest) GetBrowsable() *bool {
	return s.Browsable
}

func (s *CreateGatewayFileShareRequest) GetBucketInfos() []*CreateGatewayFileShareRequestBucketInfos {
	return s.BucketInfos
}

func (s *CreateGatewayFileShareRequest) GetBucketStub() *bool {
	return s.BucketStub
}

func (s *CreateGatewayFileShareRequest) GetBypassCacheRead() *bool {
	return s.BypassCacheRead
}

func (s *CreateGatewayFileShareRequest) GetCacheMode() *string {
	return s.CacheMode
}

func (s *CreateGatewayFileShareRequest) GetClientSideCmk() *string {
	return s.ClientSideCmk
}

func (s *CreateGatewayFileShareRequest) GetClientSideEncryption() *bool {
	return s.ClientSideEncryption
}

func (s *CreateGatewayFileShareRequest) GetDirectIO() *bool {
	return s.DirectIO
}

func (s *CreateGatewayFileShareRequest) GetDownloadLimit() *int32 {
	return s.DownloadLimit
}

func (s *CreateGatewayFileShareRequest) GetFastReclaim() *bool {
	return s.FastReclaim
}

func (s *CreateGatewayFileShareRequest) GetFrontendLimit() *int32 {
	return s.FrontendLimit
}

func (s *CreateGatewayFileShareRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *CreateGatewayFileShareRequest) GetIgnoreDelete() *bool {
	return s.IgnoreDelete
}

func (s *CreateGatewayFileShareRequest) GetInPlace() *bool {
	return s.InPlace
}

func (s *CreateGatewayFileShareRequest) GetKmsRotatePeriod() *int64 {
	return s.KmsRotatePeriod
}

func (s *CreateGatewayFileShareRequest) GetLagPeriod() *int64 {
	return s.LagPeriod
}

func (s *CreateGatewayFileShareRequest) GetLocalFilePath() *string {
	return s.LocalFilePath
}

func (s *CreateGatewayFileShareRequest) GetName() *string {
	return s.Name
}

func (s *CreateGatewayFileShareRequest) GetNfsV4Optimization() *bool {
	return s.NfsV4Optimization
}

func (s *CreateGatewayFileShareRequest) GetOssBucketName() *string {
	return s.OssBucketName
}

func (s *CreateGatewayFileShareRequest) GetOssBucketRegionId() *string {
	return s.OssBucketRegionId
}

func (s *CreateGatewayFileShareRequest) GetOssBucketSsl() *bool {
	return s.OssBucketSsl
}

func (s *CreateGatewayFileShareRequest) GetOssEndpoint() *string {
	return s.OssEndpoint
}

func (s *CreateGatewayFileShareRequest) GetPartialSyncPaths() *string {
	return s.PartialSyncPaths
}

func (s *CreateGatewayFileShareRequest) GetPathPrefix() *string {
	return s.PathPrefix
}

func (s *CreateGatewayFileShareRequest) GetPollingInterval() *int32 {
	return s.PollingInterval
}

func (s *CreateGatewayFileShareRequest) GetReadOnlyClientList() *string {
	return s.ReadOnlyClientList
}

func (s *CreateGatewayFileShareRequest) GetReadOnlyUserList() *string {
	return s.ReadOnlyUserList
}

func (s *CreateGatewayFileShareRequest) GetReadWriteClientList() *string {
	return s.ReadWriteClientList
}

func (s *CreateGatewayFileShareRequest) GetReadWriteUserList() *string {
	return s.ReadWriteUserList
}

func (s *CreateGatewayFileShareRequest) GetRemoteSync() *bool {
	return s.RemoteSync
}

func (s *CreateGatewayFileShareRequest) GetRemoteSyncDownload() *bool {
	return s.RemoteSyncDownload
}

func (s *CreateGatewayFileShareRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *CreateGatewayFileShareRequest) GetServerSideAlgorithm() *string {
	return s.ServerSideAlgorithm
}

func (s *CreateGatewayFileShareRequest) GetServerSideCmk() *string {
	return s.ServerSideCmk
}

func (s *CreateGatewayFileShareRequest) GetServerSideEncryption() *bool {
	return s.ServerSideEncryption
}

func (s *CreateGatewayFileShareRequest) GetShareProtocol() *string {
	return s.ShareProtocol
}

func (s *CreateGatewayFileShareRequest) GetSquash() *string {
	return s.Squash
}

func (s *CreateGatewayFileShareRequest) GetSupportArchive() *bool {
	return s.SupportArchive
}

func (s *CreateGatewayFileShareRequest) GetTransferAcceleration() *bool {
	return s.TransferAcceleration
}

func (s *CreateGatewayFileShareRequest) GetWindowsAcl() *bool {
	return s.WindowsAcl
}

func (s *CreateGatewayFileShareRequest) SetAccessBasedEnumeration(v bool) *CreateGatewayFileShareRequest {
	s.AccessBasedEnumeration = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetBackendLimit(v int32) *CreateGatewayFileShareRequest {
	s.BackendLimit = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetBindIPAddr(v string) *CreateGatewayFileShareRequest {
	s.BindIPAddr = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetBrowsable(v bool) *CreateGatewayFileShareRequest {
	s.Browsable = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetBucketInfos(v []*CreateGatewayFileShareRequestBucketInfos) *CreateGatewayFileShareRequest {
	s.BucketInfos = v
	return s
}

func (s *CreateGatewayFileShareRequest) SetBucketStub(v bool) *CreateGatewayFileShareRequest {
	s.BucketStub = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetBypassCacheRead(v bool) *CreateGatewayFileShareRequest {
	s.BypassCacheRead = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetCacheMode(v string) *CreateGatewayFileShareRequest {
	s.CacheMode = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetClientSideCmk(v string) *CreateGatewayFileShareRequest {
	s.ClientSideCmk = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetClientSideEncryption(v bool) *CreateGatewayFileShareRequest {
	s.ClientSideEncryption = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetDirectIO(v bool) *CreateGatewayFileShareRequest {
	s.DirectIO = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetDownloadLimit(v int32) *CreateGatewayFileShareRequest {
	s.DownloadLimit = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetFastReclaim(v bool) *CreateGatewayFileShareRequest {
	s.FastReclaim = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetFrontendLimit(v int32) *CreateGatewayFileShareRequest {
	s.FrontendLimit = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetGatewayId(v string) *CreateGatewayFileShareRequest {
	s.GatewayId = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetIgnoreDelete(v bool) *CreateGatewayFileShareRequest {
	s.IgnoreDelete = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetInPlace(v bool) *CreateGatewayFileShareRequest {
	s.InPlace = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetKmsRotatePeriod(v int64) *CreateGatewayFileShareRequest {
	s.KmsRotatePeriod = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetLagPeriod(v int64) *CreateGatewayFileShareRequest {
	s.LagPeriod = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetLocalFilePath(v string) *CreateGatewayFileShareRequest {
	s.LocalFilePath = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetName(v string) *CreateGatewayFileShareRequest {
	s.Name = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetNfsV4Optimization(v bool) *CreateGatewayFileShareRequest {
	s.NfsV4Optimization = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetOssBucketName(v string) *CreateGatewayFileShareRequest {
	s.OssBucketName = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetOssBucketRegionId(v string) *CreateGatewayFileShareRequest {
	s.OssBucketRegionId = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetOssBucketSsl(v bool) *CreateGatewayFileShareRequest {
	s.OssBucketSsl = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetOssEndpoint(v string) *CreateGatewayFileShareRequest {
	s.OssEndpoint = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetPartialSyncPaths(v string) *CreateGatewayFileShareRequest {
	s.PartialSyncPaths = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetPathPrefix(v string) *CreateGatewayFileShareRequest {
	s.PathPrefix = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetPollingInterval(v int32) *CreateGatewayFileShareRequest {
	s.PollingInterval = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetReadOnlyClientList(v string) *CreateGatewayFileShareRequest {
	s.ReadOnlyClientList = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetReadOnlyUserList(v string) *CreateGatewayFileShareRequest {
	s.ReadOnlyUserList = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetReadWriteClientList(v string) *CreateGatewayFileShareRequest {
	s.ReadWriteClientList = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetReadWriteUserList(v string) *CreateGatewayFileShareRequest {
	s.ReadWriteUserList = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetRemoteSync(v bool) *CreateGatewayFileShareRequest {
	s.RemoteSync = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetRemoteSyncDownload(v bool) *CreateGatewayFileShareRequest {
	s.RemoteSyncDownload = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetSecurityToken(v string) *CreateGatewayFileShareRequest {
	s.SecurityToken = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetServerSideAlgorithm(v string) *CreateGatewayFileShareRequest {
	s.ServerSideAlgorithm = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetServerSideCmk(v string) *CreateGatewayFileShareRequest {
	s.ServerSideCmk = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetServerSideEncryption(v bool) *CreateGatewayFileShareRequest {
	s.ServerSideEncryption = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetShareProtocol(v string) *CreateGatewayFileShareRequest {
	s.ShareProtocol = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetSquash(v string) *CreateGatewayFileShareRequest {
	s.Squash = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetSupportArchive(v bool) *CreateGatewayFileShareRequest {
	s.SupportArchive = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetTransferAcceleration(v bool) *CreateGatewayFileShareRequest {
	s.TransferAcceleration = &v
	return s
}

func (s *CreateGatewayFileShareRequest) SetWindowsAcl(v bool) *CreateGatewayFileShareRequest {
	s.WindowsAcl = &v
	return s
}

func (s *CreateGatewayFileShareRequest) Validate() error {
	if s.BucketInfos != nil {
		for _, item := range s.BucketInfos {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateGatewayFileShareRequestBucketInfos struct {
	// **[Deprecated]*	- This parameter is deprecated.
	//
	// example:
	//
	// oss-cn-hangzhou.aliyuncs.com
	Endpoint *string `json:"Endpoint,omitempty" xml:"Endpoint,omitempty"`
	// **[Deprecated]*	- This parameter is deprecated.
	//
	// example:
	//
	// test-aliyun
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// **[Deprecated]*	- This parameter is deprecated.
	//
	// example:
	//
	// test1
	PathPrefix *string `json:"PathPrefix,omitempty" xml:"PathPrefix,omitempty"`
}

func (s CreateGatewayFileShareRequestBucketInfos) String() string {
	return dara.Prettify(s)
}

func (s CreateGatewayFileShareRequestBucketInfos) GoString() string {
	return s.String()
}

func (s *CreateGatewayFileShareRequestBucketInfos) GetEndpoint() *string {
	return s.Endpoint
}

func (s *CreateGatewayFileShareRequestBucketInfos) GetName() *string {
	return s.Name
}

func (s *CreateGatewayFileShareRequestBucketInfos) GetPathPrefix() *string {
	return s.PathPrefix
}

func (s *CreateGatewayFileShareRequestBucketInfos) SetEndpoint(v string) *CreateGatewayFileShareRequestBucketInfos {
	s.Endpoint = &v
	return s
}

func (s *CreateGatewayFileShareRequestBucketInfos) SetName(v string) *CreateGatewayFileShareRequestBucketInfos {
	s.Name = &v
	return s
}

func (s *CreateGatewayFileShareRequestBucketInfos) SetPathPrefix(v string) *CreateGatewayFileShareRequestBucketInfos {
	s.PathPrefix = &v
	return s
}

func (s *CreateGatewayFileShareRequestBucketInfos) Validate() error {
	return dara.Validate(s)
}

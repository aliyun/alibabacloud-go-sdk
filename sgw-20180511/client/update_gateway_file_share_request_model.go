// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateGatewayFileShareRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAccessBasedEnumeration(v bool) *UpdateGatewayFileShareRequest
	GetAccessBasedEnumeration() *bool
	SetBackendLimit(v int32) *UpdateGatewayFileShareRequest
	GetBackendLimit() *int32
	SetBrowsable(v bool) *UpdateGatewayFileShareRequest
	GetBrowsable() *bool
	SetBypassCacheRead(v bool) *UpdateGatewayFileShareRequest
	GetBypassCacheRead() *bool
	SetCacheMode(v string) *UpdateGatewayFileShareRequest
	GetCacheMode() *string
	SetClientSideCmk(v string) *UpdateGatewayFileShareRequest
	GetClientSideCmk() *string
	SetClientSideEncryption(v bool) *UpdateGatewayFileShareRequest
	GetClientSideEncryption() *bool
	SetDirectIO(v bool) *UpdateGatewayFileShareRequest
	GetDirectIO() *bool
	SetDownloadLimit(v int32) *UpdateGatewayFileShareRequest
	GetDownloadLimit() *int32
	SetFastReclaim(v bool) *UpdateGatewayFileShareRequest
	GetFastReclaim() *bool
	SetFrontendLimit(v int32) *UpdateGatewayFileShareRequest
	GetFrontendLimit() *int32
	SetGatewayId(v string) *UpdateGatewayFileShareRequest
	GetGatewayId() *string
	SetIgnoreDelete(v bool) *UpdateGatewayFileShareRequest
	GetIgnoreDelete() *bool
	SetInPlace(v bool) *UpdateGatewayFileShareRequest
	GetInPlace() *bool
	SetIndexId(v string) *UpdateGatewayFileShareRequest
	GetIndexId() *string
	SetKmsRotatePeriod(v int64) *UpdateGatewayFileShareRequest
	GetKmsRotatePeriod() *int64
	SetLagPeriod(v int64) *UpdateGatewayFileShareRequest
	GetLagPeriod() *int64
	SetName(v string) *UpdateGatewayFileShareRequest
	GetName() *string
	SetNfsV4Optimization(v bool) *UpdateGatewayFileShareRequest
	GetNfsV4Optimization() *bool
	SetPollingInterval(v int32) *UpdateGatewayFileShareRequest
	GetPollingInterval() *int32
	SetReadOnlyClientList(v string) *UpdateGatewayFileShareRequest
	GetReadOnlyClientList() *string
	SetReadOnlyUserList(v string) *UpdateGatewayFileShareRequest
	GetReadOnlyUserList() *string
	SetReadWriteClientList(v string) *UpdateGatewayFileShareRequest
	GetReadWriteClientList() *string
	SetReadWriteUserList(v string) *UpdateGatewayFileShareRequest
	GetReadWriteUserList() *string
	SetRemoteSync(v bool) *UpdateGatewayFileShareRequest
	GetRemoteSync() *bool
	SetRemoteSyncDownload(v bool) *UpdateGatewayFileShareRequest
	GetRemoteSyncDownload() *bool
	SetSecurityToken(v string) *UpdateGatewayFileShareRequest
	GetSecurityToken() *string
	SetServerSideAlgorithm(v string) *UpdateGatewayFileShareRequest
	GetServerSideAlgorithm() *string
	SetServerSideCmk(v string) *UpdateGatewayFileShareRequest
	GetServerSideCmk() *string
	SetServerSideEncryption(v bool) *UpdateGatewayFileShareRequest
	GetServerSideEncryption() *bool
	SetSquash(v string) *UpdateGatewayFileShareRequest
	GetSquash() *string
	SetTransferAcceleration(v bool) *UpdateGatewayFileShareRequest
	GetTransferAcceleration() *bool
	SetWindowsAcl(v bool) *UpdateGatewayFileShareRequest
	GetWindowsAcl() *bool
}

type UpdateGatewayFileShareRequest struct {
	// Specifies whether to enable Windows access-based enumeration (ABE) over the SMB protocol. This parameter takes effect only when the \`WindowsAcl\` parameter is set to \`true\`. Valid values:
	//
	// - false (default): No.
	//
	// - true: Yes.
	//
	// > 	- This parameter is available for file gateways that run version 1.0.45 or later.
	//
	// example:
	//
	// false
	AccessBasedEnumeration *bool `json:"AccessBasedEnumeration,omitempty" xml:"AccessBasedEnumeration,omitempty"`
	// The maximum upload speed of the file share, in MB/s. Valid values: 0 to 1280. A value of 0 indicates no limit.
	//
	// > If you also set FrontendLimit, the value of BackendLimit cannot be less than the value of FrontendLimit.
	//
	// example:
	//
	// 0
	BackendLimit *int32 `json:"BackendLimit,omitempty" xml:"BackendLimit,omitempty"`
	// Specifies whether the file share is browsable over the SMB protocol. A browsable file share can be discovered in Network Neighborhood. Valid values:
	//
	// - true (default): Yes.
	//
	// - false: No.
	//
	// > 	- This parameter is invalid for the NFS protocol.
	//
	// example:
	//
	// false
	Browsable *bool `json:"Browsable,omitempty" xml:"Browsable,omitempty"`
	// Specifies whether to enable direct OSS reads for the file share. If enabled, data is read directly from OSS without passing through the gateway cache. Valid values:
	//
	// - false (default): No.
	//
	// - true: Yes.
	//
	// > 	- This feature is not recommended for most use cases.
	//
	// example:
	//
	// false
	BypassCacheRead *bool `json:"BypassCacheRead,omitempty" xml:"BypassCacheRead,omitempty"`
	// The cache mode of the file share. Call the DescribeGatewayFileShares operation to obtain the cache mode. This parameter cannot be modified.
	//
	// example:
	//
	// Cache
	CacheMode *string `json:"CacheMode,omitempty" xml:"CacheMode,omitempty"`
	// Deprecated.
	//
	// example:
	//
	// b1e08822-1e9c-4f8e-9dd1-a740cb200***
	ClientSideCmk *string `json:"ClientSideCmk,omitempty" xml:"ClientSideCmk,omitempty"`
	// Deprecated.
	//
	// example:
	//
	// false
	ClientSideEncryption *bool `json:"ClientSideEncryption,omitempty" xml:"ClientSideEncryption,omitempty"`
	// Specifies whether to enable Direct I/O (DirectIO) for data transfer on the file share. Valid values:
	//
	// - false (default): No.
	//
	// - true: Yes.
	//
	// example:
	//
	// false
	DirectIO *bool `json:"DirectIO,omitempty" xml:"DirectIO,omitempty"`
	// The maximum download speed of the file share, in MB/s. Valid values: 0 to 12800. A value of 0 indicates no limit. This parameter can be set only if the file share is in replication mode and file data download is enabled. This parameter is available for file gateways that run version 1.3.0 or later.
	//
	// > This parameter is valid only when remote sync is enabled for the file share or the file share is added to an express synchronization group.
	//
	// example:
	//
	// 0
	DownloadLimit *int32 `json:"DownloadLimit,omitempty" xml:"DownloadLimit,omitempty"`
	// Specifies whether to enable upload optimization for the file share. This feature is suitable for scenarios where data is only backed up to the cloud. Valid values:
	//
	// - false (default): No.
	//
	// - true: Yes.
	//
	// > This parameter is available for file gateways that run version 1.0.39 or later.
	//
	// example:
	//
	// true
	FastReclaim *bool `json:"FastReclaim,omitempty" xml:"FastReclaim,omitempty"`
	// The maximum write speed of the file share, in MB/s. Valid values: 0 to 1280. A value of 0 indicates no limit.
	//
	// example:
	//
	// 0
	FrontendLimit *int32 `json:"FrontendLimit,omitempty" xml:"FrontendLimit,omitempty"`
	// The ID of the gateway.
	//
	// This parameter is required.
	//
	// example:
	//
	// gw-000c6hshwukkbryp****
	GatewayId *string `json:"GatewayId,omitempty" xml:"GatewayId,omitempty"`
	// Specifies whether to ignore file deletions. If this feature is enabled, deleting a file on the gateway does not delete the corresponding file in OSS. Valid values:
	//
	// - false (default): No.
	//
	// - true: Yes.
	//
	// > This parameter is available for file gateways that run version 1.0.40 or later.
	//
	// example:
	//
	// true
	IgnoreDelete *bool `json:"IgnoreDelete,omitempty" xml:"IgnoreDelete,omitempty"`
	// This parameter is deprecated. Do not set this parameter.
	//
	// example:
	//
	// false
	InPlace *bool `json:"InPlace,omitempty" xml:"InPlace,omitempty"`
	// The ID of the file share. Call the DescribeGatewayFileShares operation to obtain the ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// NFStest
	IndexId *string `json:"IndexId,omitempty" xml:"IndexId,omitempty"`
	// Deprecated.
	//
	// example:
	//
	// 0
	KmsRotatePeriod *int64 `json:"KmsRotatePeriod,omitempty" xml:"KmsRotatePeriod,omitempty"`
	// The synchronization latency, in seconds. This is the delay for synchronizing the gateway\"s local cache with OSS. Valid values: 5 to 120. The default value is 5.
	//
	// > - This parameter is available for file gateways that run version 1.0.40 or later.
	//
	// example:
	//
	// 5
	LagPeriod *int64 `json:"LagPeriod,omitempty" xml:"LagPeriod,omitempty"`
	// The name of the file share. Call the DescribeGatewayFileShares operation to obtain the name. This parameter cannot be modified.
	//
	// This parameter is required.
	//
	// example:
	//
	// name
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Specifies whether to enable NFSv4 optimization to improve mount and upload efficiency over the NFS protocol. Valid values:
	//
	// - false (default): No.
	//
	// - true: Yes.
	//
	// > 	- After you enable this feature, you cannot mount the file share using NFSv3. This parameter is available for file gateways that run version 1.2.0 or later.
	//
	// example:
	//
	// true
	NfsV4Optimization *bool `json:"NfsV4Optimization,omitempty" xml:"NfsV4Optimization,omitempty"`
	// The remote sync interval, in seconds. This parameter is required if you enable remote sync. Valid values: 15 to 36000.
	//
	// > If the file share is in replication mode and remote sync is enabled to download file data, the valid values are 3600 to 36000.
	//
	// example:
	//
	// 36000
	PollingInterval *int32 `json:"PollingInterval,omitempty" xml:"PollingInterval,omitempty"`
	// The list of clients that have read-only permissions on the file share over the NFS protocol. The clients can be IP addresses or IP address ranges. Separate multiple clients with commas (,).
	//
	// example:
	//
	// 172.16.146.100
	ReadOnlyClientList *string `json:"ReadOnlyClientList,omitempty" xml:"ReadOnlyClientList,omitempty"`
	// The list of users who have read-only permissions on the file share over the SMB protocol. Separate multiple users with commas (,).
	//
	// > - This parameter is invalid for the NFS protocol.
	//
	// example:
	//
	// user1,user2
	ReadOnlyUserList *string `json:"ReadOnlyUserList,omitempty" xml:"ReadOnlyUserList,omitempty"`
	// The list of clients that have read and write permissions on the file share over the NFS protocol. The clients can be IP addresses or IP address ranges. Separate multiple clients with commas (,).
	//
	// example:
	//
	// 172.16.146.100
	ReadWriteClientList *string `json:"ReadWriteClientList,omitempty" xml:"ReadWriteClientList,omitempty"`
	// The list of users who have read and write permissions on the file share over the SMB protocol. Separate multiple users with commas (,).
	//
	// > - This parameter is invalid for the NFS protocol.
	//
	// example:
	//
	// user1,user2
	ReadWriteUserList *string `json:"ReadWriteUserList,omitempty" xml:"ReadWriteUserList,omitempty"`
	// Specifies whether to enable remote sync for the file share. Valid values:
	//
	// - false (default): No.
	//
	// - true: Yes.
	//
	// example:
	//
	// true
	RemoteSync *bool `json:"RemoteSync,omitempty" xml:"RemoteSync,omitempty"`
	// Specifies whether to download file data in replication mode. This parameter is available for file gateways that run version 1.2.0 or later. Valid values:
	//
	// - false (default): No.
	//
	// - true: Yes.
	//
	// > This parameter is valid only when remote sync is enabled for the file share or the file share is added to an express synchronization group.
	//
	// example:
	//
	// false
	RemoteSyncDownload *bool   `json:"RemoteSyncDownload,omitempty" xml:"RemoteSyncDownload,omitempty"`
	SecurityToken      *string `json:"SecurityToken,omitempty" xml:"SecurityToken,omitempty"`
	// Deprecated.
	//
	// example:
	//
	// AES256
	ServerSideAlgorithm *string `json:"ServerSideAlgorithm,omitempty" xml:"ServerSideAlgorithm,omitempty"`
	// Deprecated.
	//
	// example:
	//
	// b1e08822-1e9c-4f8e-9dd1-a740cb200***
	ServerSideCmk *string `json:"ServerSideCmk,omitempty" xml:"ServerSideCmk,omitempty"`
	// Deprecated.
	//
	// example:
	//
	// false
	ServerSideEncryption *bool `json:"ServerSideEncryption,omitempty" xml:"ServerSideEncryption,omitempty"`
	// The user mapping for the file share over the NFS protocol. The default value is none. Valid values:
	//
	// - none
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
	// Specifies whether to enable transfer acceleration for the file share. The corresponding OSS bucket must also have transfer acceleration enabled.
	//
	// > - This parameter is available for file gateways that run version 1.3.0 or later.
	//
	// example:
	//
	// false
	TransferAcceleration *bool `json:"TransferAcceleration,omitempty" xml:"TransferAcceleration,omitempty"`
	// Specifies whether to enable access control through a Windows access control list (ACL) over the SMB protocol. This feature requires an Active Directory (AD) domain. Valid values:
	//
	// - false (default): No.
	//
	// - true: Yes.
	//
	// > This parameter is available for file gateways that run version 1.0.45 or later.
	//
	// example:
	//
	// false
	WindowsAcl *bool `json:"WindowsAcl,omitempty" xml:"WindowsAcl,omitempty"`
}

func (s UpdateGatewayFileShareRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateGatewayFileShareRequest) GoString() string {
	return s.String()
}

func (s *UpdateGatewayFileShareRequest) GetAccessBasedEnumeration() *bool {
	return s.AccessBasedEnumeration
}

func (s *UpdateGatewayFileShareRequest) GetBackendLimit() *int32 {
	return s.BackendLimit
}

func (s *UpdateGatewayFileShareRequest) GetBrowsable() *bool {
	return s.Browsable
}

func (s *UpdateGatewayFileShareRequest) GetBypassCacheRead() *bool {
	return s.BypassCacheRead
}

func (s *UpdateGatewayFileShareRequest) GetCacheMode() *string {
	return s.CacheMode
}

func (s *UpdateGatewayFileShareRequest) GetClientSideCmk() *string {
	return s.ClientSideCmk
}

func (s *UpdateGatewayFileShareRequest) GetClientSideEncryption() *bool {
	return s.ClientSideEncryption
}

func (s *UpdateGatewayFileShareRequest) GetDirectIO() *bool {
	return s.DirectIO
}

func (s *UpdateGatewayFileShareRequest) GetDownloadLimit() *int32 {
	return s.DownloadLimit
}

func (s *UpdateGatewayFileShareRequest) GetFastReclaim() *bool {
	return s.FastReclaim
}

func (s *UpdateGatewayFileShareRequest) GetFrontendLimit() *int32 {
	return s.FrontendLimit
}

func (s *UpdateGatewayFileShareRequest) GetGatewayId() *string {
	return s.GatewayId
}

func (s *UpdateGatewayFileShareRequest) GetIgnoreDelete() *bool {
	return s.IgnoreDelete
}

func (s *UpdateGatewayFileShareRequest) GetInPlace() *bool {
	return s.InPlace
}

func (s *UpdateGatewayFileShareRequest) GetIndexId() *string {
	return s.IndexId
}

func (s *UpdateGatewayFileShareRequest) GetKmsRotatePeriod() *int64 {
	return s.KmsRotatePeriod
}

func (s *UpdateGatewayFileShareRequest) GetLagPeriod() *int64 {
	return s.LagPeriod
}

func (s *UpdateGatewayFileShareRequest) GetName() *string {
	return s.Name
}

func (s *UpdateGatewayFileShareRequest) GetNfsV4Optimization() *bool {
	return s.NfsV4Optimization
}

func (s *UpdateGatewayFileShareRequest) GetPollingInterval() *int32 {
	return s.PollingInterval
}

func (s *UpdateGatewayFileShareRequest) GetReadOnlyClientList() *string {
	return s.ReadOnlyClientList
}

func (s *UpdateGatewayFileShareRequest) GetReadOnlyUserList() *string {
	return s.ReadOnlyUserList
}

func (s *UpdateGatewayFileShareRequest) GetReadWriteClientList() *string {
	return s.ReadWriteClientList
}

func (s *UpdateGatewayFileShareRequest) GetReadWriteUserList() *string {
	return s.ReadWriteUserList
}

func (s *UpdateGatewayFileShareRequest) GetRemoteSync() *bool {
	return s.RemoteSync
}

func (s *UpdateGatewayFileShareRequest) GetRemoteSyncDownload() *bool {
	return s.RemoteSyncDownload
}

func (s *UpdateGatewayFileShareRequest) GetSecurityToken() *string {
	return s.SecurityToken
}

func (s *UpdateGatewayFileShareRequest) GetServerSideAlgorithm() *string {
	return s.ServerSideAlgorithm
}

func (s *UpdateGatewayFileShareRequest) GetServerSideCmk() *string {
	return s.ServerSideCmk
}

func (s *UpdateGatewayFileShareRequest) GetServerSideEncryption() *bool {
	return s.ServerSideEncryption
}

func (s *UpdateGatewayFileShareRequest) GetSquash() *string {
	return s.Squash
}

func (s *UpdateGatewayFileShareRequest) GetTransferAcceleration() *bool {
	return s.TransferAcceleration
}

func (s *UpdateGatewayFileShareRequest) GetWindowsAcl() *bool {
	return s.WindowsAcl
}

func (s *UpdateGatewayFileShareRequest) SetAccessBasedEnumeration(v bool) *UpdateGatewayFileShareRequest {
	s.AccessBasedEnumeration = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetBackendLimit(v int32) *UpdateGatewayFileShareRequest {
	s.BackendLimit = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetBrowsable(v bool) *UpdateGatewayFileShareRequest {
	s.Browsable = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetBypassCacheRead(v bool) *UpdateGatewayFileShareRequest {
	s.BypassCacheRead = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetCacheMode(v string) *UpdateGatewayFileShareRequest {
	s.CacheMode = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetClientSideCmk(v string) *UpdateGatewayFileShareRequest {
	s.ClientSideCmk = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetClientSideEncryption(v bool) *UpdateGatewayFileShareRequest {
	s.ClientSideEncryption = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetDirectIO(v bool) *UpdateGatewayFileShareRequest {
	s.DirectIO = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetDownloadLimit(v int32) *UpdateGatewayFileShareRequest {
	s.DownloadLimit = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetFastReclaim(v bool) *UpdateGatewayFileShareRequest {
	s.FastReclaim = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetFrontendLimit(v int32) *UpdateGatewayFileShareRequest {
	s.FrontendLimit = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetGatewayId(v string) *UpdateGatewayFileShareRequest {
	s.GatewayId = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetIgnoreDelete(v bool) *UpdateGatewayFileShareRequest {
	s.IgnoreDelete = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetInPlace(v bool) *UpdateGatewayFileShareRequest {
	s.InPlace = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetIndexId(v string) *UpdateGatewayFileShareRequest {
	s.IndexId = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetKmsRotatePeriod(v int64) *UpdateGatewayFileShareRequest {
	s.KmsRotatePeriod = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetLagPeriod(v int64) *UpdateGatewayFileShareRequest {
	s.LagPeriod = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetName(v string) *UpdateGatewayFileShareRequest {
	s.Name = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetNfsV4Optimization(v bool) *UpdateGatewayFileShareRequest {
	s.NfsV4Optimization = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetPollingInterval(v int32) *UpdateGatewayFileShareRequest {
	s.PollingInterval = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetReadOnlyClientList(v string) *UpdateGatewayFileShareRequest {
	s.ReadOnlyClientList = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetReadOnlyUserList(v string) *UpdateGatewayFileShareRequest {
	s.ReadOnlyUserList = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetReadWriteClientList(v string) *UpdateGatewayFileShareRequest {
	s.ReadWriteClientList = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetReadWriteUserList(v string) *UpdateGatewayFileShareRequest {
	s.ReadWriteUserList = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetRemoteSync(v bool) *UpdateGatewayFileShareRequest {
	s.RemoteSync = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetRemoteSyncDownload(v bool) *UpdateGatewayFileShareRequest {
	s.RemoteSyncDownload = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetSecurityToken(v string) *UpdateGatewayFileShareRequest {
	s.SecurityToken = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetServerSideAlgorithm(v string) *UpdateGatewayFileShareRequest {
	s.ServerSideAlgorithm = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetServerSideCmk(v string) *UpdateGatewayFileShareRequest {
	s.ServerSideCmk = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetServerSideEncryption(v bool) *UpdateGatewayFileShareRequest {
	s.ServerSideEncryption = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetSquash(v string) *UpdateGatewayFileShareRequest {
	s.Squash = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetTransferAcceleration(v bool) *UpdateGatewayFileShareRequest {
	s.TransferAcceleration = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) SetWindowsAcl(v bool) *UpdateGatewayFileShareRequest {
	s.WindowsAcl = &v
	return s
}

func (s *UpdateGatewayFileShareRequest) Validate() error {
	return dara.Validate(s)
}

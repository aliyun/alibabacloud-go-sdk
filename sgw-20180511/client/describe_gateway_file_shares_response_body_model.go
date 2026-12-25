// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayFileSharesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeGatewayFileSharesResponseBody
	GetCode() *string
	SetFileShares(v *DescribeGatewayFileSharesResponseBodyFileShares) *DescribeGatewayFileSharesResponseBody
	GetFileShares() *DescribeGatewayFileSharesResponseBodyFileShares
	SetMessage(v string) *DescribeGatewayFileSharesResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeGatewayFileSharesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeGatewayFileSharesResponseBody
	GetSuccess() *bool
}

type DescribeGatewayFileSharesResponseBody struct {
	// The status code. A status code of 200 indicates that the request is successful.
	//
	// example:
	//
	// 200
	Code       *string                                          `json:"Code,omitempty" xml:"Code,omitempty"`
	FileShares *DescribeGatewayFileSharesResponseBodyFileShares `json:"FileShares,omitempty" xml:"FileShares,omitempty" type:"Struct"`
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
	// 9A3C3C32-3F37-4658-9D38-945D0799CA0E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The request result. Valid values:
	//
	// - true: The request is successful.
	//
	// - false: The request fails.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeGatewayFileSharesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayFileSharesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeGatewayFileSharesResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeGatewayFileSharesResponseBody) GetFileShares() *DescribeGatewayFileSharesResponseBodyFileShares {
	return s.FileShares
}

func (s *DescribeGatewayFileSharesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeGatewayFileSharesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeGatewayFileSharesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeGatewayFileSharesResponseBody) SetCode(v string) *DescribeGatewayFileSharesResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBody) SetFileShares(v *DescribeGatewayFileSharesResponseBodyFileShares) *DescribeGatewayFileSharesResponseBody {
	s.FileShares = v
	return s
}

func (s *DescribeGatewayFileSharesResponseBody) SetMessage(v string) *DescribeGatewayFileSharesResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBody) SetRequestId(v string) *DescribeGatewayFileSharesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBody) SetSuccess(v bool) *DescribeGatewayFileSharesResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBody) Validate() error {
	if s.FileShares != nil {
		if err := s.FileShares.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeGatewayFileSharesResponseBodyFileShares struct {
	FileShare []*DescribeGatewayFileSharesResponseBodyFileSharesFileShare `json:"FileShare,omitempty" xml:"FileShare,omitempty" type:"Repeated"`
}

func (s DescribeGatewayFileSharesResponseBodyFileShares) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayFileSharesResponseBodyFileShares) GoString() string {
	return s.String()
}

func (s *DescribeGatewayFileSharesResponseBodyFileShares) GetFileShare() []*DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	return s.FileShare
}

func (s *DescribeGatewayFileSharesResponseBodyFileShares) SetFileShare(v []*DescribeGatewayFileSharesResponseBodyFileSharesFileShare) *DescribeGatewayFileSharesResponseBodyFileShares {
	s.FileShare = v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileShares) Validate() error {
	if s.FileShare != nil {
		for _, item := range s.FileShare {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeGatewayFileSharesResponseBodyFileSharesFileShare struct {
	AccessBasedEnumeration *bool   `json:"AccessBasedEnumeration,omitempty" xml:"AccessBasedEnumeration,omitempty"`
	ActiveMessages         *int64  `json:"ActiveMessages,omitempty" xml:"ActiveMessages,omitempty"`
	Address                *string `json:"Address,omitempty" xml:"Address,omitempty"`
	BeLimit                *int32  `json:"BeLimit,omitempty" xml:"BeLimit,omitempty"`
	BindIPAddr             *string `json:"BindIPAddr,omitempty" xml:"BindIPAddr,omitempty"`
	Browsable              *bool   `json:"Browsable,omitempty" xml:"Browsable,omitempty"`
	BucketInfos            *string `json:"BucketInfos,omitempty" xml:"BucketInfos,omitempty"`
	BucketsStub            *bool   `json:"BucketsStub,omitempty" xml:"BucketsStub,omitempty"`
	BypassCacheRead        *bool   `json:"BypassCacheRead,omitempty" xml:"BypassCacheRead,omitempty"`
	CacheMode              *string `json:"CacheMode,omitempty" xml:"CacheMode,omitempty"`
	ClientSideCmk          *string `json:"ClientSideCmk,omitempty" xml:"ClientSideCmk,omitempty"`
	ClientSideEncryption   *bool   `json:"ClientSideEncryption,omitempty" xml:"ClientSideEncryption,omitempty"`
	DirectIO               *bool   `json:"DirectIO,omitempty" xml:"DirectIO,omitempty"`
	DiskId                 *string `json:"DiskId,omitempty" xml:"DiskId,omitempty"`
	DiskType               *string `json:"DiskType,omitempty" xml:"DiskType,omitempty"`
	DownloadLimit          *int32  `json:"DownloadLimit,omitempty" xml:"DownloadLimit,omitempty"`
	DownloadQueue          *int64  `json:"DownloadQueue,omitempty" xml:"DownloadQueue,omitempty"`
	DownloadRate           *int64  `json:"DownloadRate,omitempty" xml:"DownloadRate,omitempty"`
	Enabled                *bool   `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	ExpressSyncId          *string `json:"ExpressSyncId,omitempty" xml:"ExpressSyncId,omitempty"`
	FastReclaim            *bool   `json:"FastReclaim,omitempty" xml:"FastReclaim,omitempty"`
	FeLimit                *int32  `json:"FeLimit,omitempty" xml:"FeLimit,omitempty"`
	FileNumLimit           *int64  `json:"FileNumLimit,omitempty" xml:"FileNumLimit,omitempty"`
	FsSizeLimit            *int64  `json:"FsSizeLimit,omitempty" xml:"FsSizeLimit,omitempty"`
	HighWatermark          *int32  `json:"HighWatermark,omitempty" xml:"HighWatermark,omitempty"`
	IgnoreDelete           *bool   `json:"IgnoreDelete,omitempty" xml:"IgnoreDelete,omitempty"`
	InPlace                *bool   `json:"InPlace,omitempty" xml:"InPlace,omitempty"`
	InRate                 *int64  `json:"InRate,omitempty" xml:"InRate,omitempty"`
	IndexId                *string `json:"IndexId,omitempty" xml:"IndexId,omitempty"`
	KmsRotatePeriod        *string `json:"KmsRotatePeriod,omitempty" xml:"KmsRotatePeriod,omitempty"`
	LagPeriod              *int64  `json:"LagPeriod,omitempty" xml:"LagPeriod,omitempty"`
	LocalPath              *string `json:"LocalPath,omitempty" xml:"LocalPath,omitempty"`
	LowWatermark           *int32  `json:"LowWatermark,omitempty" xml:"LowWatermark,omitempty"`
	MnsHealth              *string `json:"MnsHealth,omitempty" xml:"MnsHealth,omitempty"`
	Name                   *string `json:"Name,omitempty" xml:"Name,omitempty"`
	NfsV4Optimization      *bool   `json:"NfsV4Optimization,omitempty" xml:"NfsV4Optimization,omitempty"`
	NoPartition            *bool   `json:"NoPartition,omitempty" xml:"NoPartition,omitempty"`
	ObsoleteBuckets        *string `json:"ObsoleteBuckets,omitempty" xml:"ObsoleteBuckets,omitempty"`
	OssBucketName          *string `json:"OssBucketName,omitempty" xml:"OssBucketName,omitempty"`
	OssBucketRegionId      *string `json:"OssBucketRegionId,omitempty" xml:"OssBucketRegionId,omitempty"`
	OssBucketSsl           *bool   `json:"OssBucketSsl,omitempty" xml:"OssBucketSsl,omitempty"`
	OssEndpoint            *string `json:"OssEndpoint,omitempty" xml:"OssEndpoint,omitempty"`
	OssHealth              *string `json:"OssHealth,omitempty" xml:"OssHealth,omitempty"`
	OssUsed                *int64  `json:"OssUsed,omitempty" xml:"OssUsed,omitempty"`
	OutRate                *int64  `json:"OutRate,omitempty" xml:"OutRate,omitempty"`
	PartialSyncPaths       *string `json:"PartialSyncPaths,omitempty" xml:"PartialSyncPaths,omitempty"`
	PathPrefix             *string `json:"PathPrefix,omitempty" xml:"PathPrefix,omitempty"`
	PollingInterval        *int32  `json:"PollingInterval,omitempty" xml:"PollingInterval,omitempty"`
	Protocol               *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
	RemainingMetaSpace     *int64  `json:"RemainingMetaSpace,omitempty" xml:"RemainingMetaSpace,omitempty"`
	RemoteSync             *bool   `json:"RemoteSync,omitempty" xml:"RemoteSync,omitempty"`
	RemoteSyncDownload     *bool   `json:"RemoteSyncDownload,omitempty" xml:"RemoteSyncDownload,omitempty"`
	RoClientList           *string `json:"RoClientList,omitempty" xml:"RoClientList,omitempty"`
	RoUserList             *string `json:"RoUserList,omitempty" xml:"RoUserList,omitempty"`
	RwClientList           *string `json:"RwClientList,omitempty" xml:"RwClientList,omitempty"`
	RwUserList             *string `json:"RwUserList,omitempty" xml:"RwUserList,omitempty"`
	ServerSideAlgorithm    *string `json:"ServerSideAlgorithm,omitempty" xml:"ServerSideAlgorithm,omitempty"`
	ServerSideCmk          *string `json:"ServerSideCmk,omitempty" xml:"ServerSideCmk,omitempty"`
	ServerSideEncryption   *bool   `json:"ServerSideEncryption,omitempty" xml:"ServerSideEncryption,omitempty"`
	Size                   *int64  `json:"Size,omitempty" xml:"Size,omitempty"`
	Squash                 *string `json:"Squash,omitempty" xml:"Squash,omitempty"`
	State                  *string `json:"State,omitempty" xml:"State,omitempty"`
	Status                 *string `json:"Status,omitempty" xml:"Status,omitempty"`
	SupportArchive         *bool   `json:"SupportArchive,omitempty" xml:"SupportArchive,omitempty"`
	SyncProgress           *int32  `json:"SyncProgress,omitempty" xml:"SyncProgress,omitempty"`
	Throttling             *bool   `json:"Throttling,omitempty" xml:"Throttling,omitempty"`
	TotalDownload          *int64  `json:"TotalDownload,omitempty" xml:"TotalDownload,omitempty"`
	TotalUpload            *int64  `json:"TotalUpload,omitempty" xml:"TotalUpload,omitempty"`
	TransferAcceleration   *bool   `json:"TransferAcceleration,omitempty" xml:"TransferAcceleration,omitempty"`
	UploadQueue            *int64  `json:"UploadQueue,omitempty" xml:"UploadQueue,omitempty"`
	Used                   *int64  `json:"Used,omitempty" xml:"Used,omitempty"`
	WindowsAcl             *bool   `json:"WindowsAcl,omitempty" xml:"WindowsAcl,omitempty"`
}

func (s DescribeGatewayFileSharesResponseBodyFileSharesFileShare) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GoString() string {
	return s.String()
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetAccessBasedEnumeration() *bool {
	return s.AccessBasedEnumeration
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetActiveMessages() *int64 {
	return s.ActiveMessages
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetAddress() *string {
	return s.Address
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetBeLimit() *int32 {
	return s.BeLimit
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetBindIPAddr() *string {
	return s.BindIPAddr
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetBrowsable() *bool {
	return s.Browsable
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetBucketInfos() *string {
	return s.BucketInfos
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetBucketsStub() *bool {
	return s.BucketsStub
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetBypassCacheRead() *bool {
	return s.BypassCacheRead
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetCacheMode() *string {
	return s.CacheMode
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetClientSideCmk() *string {
	return s.ClientSideCmk
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetClientSideEncryption() *bool {
	return s.ClientSideEncryption
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetDirectIO() *bool {
	return s.DirectIO
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetDiskId() *string {
	return s.DiskId
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetDiskType() *string {
	return s.DiskType
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetDownloadLimit() *int32 {
	return s.DownloadLimit
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetDownloadQueue() *int64 {
	return s.DownloadQueue
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetDownloadRate() *int64 {
	return s.DownloadRate
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetEnabled() *bool {
	return s.Enabled
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetExpressSyncId() *string {
	return s.ExpressSyncId
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetFastReclaim() *bool {
	return s.FastReclaim
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetFeLimit() *int32 {
	return s.FeLimit
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetFileNumLimit() *int64 {
	return s.FileNumLimit
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetFsSizeLimit() *int64 {
	return s.FsSizeLimit
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetHighWatermark() *int32 {
	return s.HighWatermark
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetIgnoreDelete() *bool {
	return s.IgnoreDelete
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetInPlace() *bool {
	return s.InPlace
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetInRate() *int64 {
	return s.InRate
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetIndexId() *string {
	return s.IndexId
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetKmsRotatePeriod() *string {
	return s.KmsRotatePeriod
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetLagPeriod() *int64 {
	return s.LagPeriod
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetLocalPath() *string {
	return s.LocalPath
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetLowWatermark() *int32 {
	return s.LowWatermark
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetMnsHealth() *string {
	return s.MnsHealth
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetName() *string {
	return s.Name
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetNfsV4Optimization() *bool {
	return s.NfsV4Optimization
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetNoPartition() *bool {
	return s.NoPartition
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetObsoleteBuckets() *string {
	return s.ObsoleteBuckets
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetOssBucketName() *string {
	return s.OssBucketName
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetOssBucketRegionId() *string {
	return s.OssBucketRegionId
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetOssBucketSsl() *bool {
	return s.OssBucketSsl
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetOssEndpoint() *string {
	return s.OssEndpoint
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetOssHealth() *string {
	return s.OssHealth
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetOssUsed() *int64 {
	return s.OssUsed
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetOutRate() *int64 {
	return s.OutRate
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetPartialSyncPaths() *string {
	return s.PartialSyncPaths
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetPathPrefix() *string {
	return s.PathPrefix
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetPollingInterval() *int32 {
	return s.PollingInterval
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetProtocol() *string {
	return s.Protocol
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetRemainingMetaSpace() *int64 {
	return s.RemainingMetaSpace
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetRemoteSync() *bool {
	return s.RemoteSync
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetRemoteSyncDownload() *bool {
	return s.RemoteSyncDownload
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetRoClientList() *string {
	return s.RoClientList
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetRoUserList() *string {
	return s.RoUserList
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetRwClientList() *string {
	return s.RwClientList
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetRwUserList() *string {
	return s.RwUserList
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetServerSideAlgorithm() *string {
	return s.ServerSideAlgorithm
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetServerSideCmk() *string {
	return s.ServerSideCmk
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetServerSideEncryption() *bool {
	return s.ServerSideEncryption
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetSize() *int64 {
	return s.Size
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetSquash() *string {
	return s.Squash
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetState() *string {
	return s.State
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetStatus() *string {
	return s.Status
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetSupportArchive() *bool {
	return s.SupportArchive
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetSyncProgress() *int32 {
	return s.SyncProgress
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetThrottling() *bool {
	return s.Throttling
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetTotalDownload() *int64 {
	return s.TotalDownload
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetTotalUpload() *int64 {
	return s.TotalUpload
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetTransferAcceleration() *bool {
	return s.TransferAcceleration
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetUploadQueue() *int64 {
	return s.UploadQueue
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetUsed() *int64 {
	return s.Used
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) GetWindowsAcl() *bool {
	return s.WindowsAcl
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetAccessBasedEnumeration(v bool) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.AccessBasedEnumeration = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetActiveMessages(v int64) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.ActiveMessages = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetAddress(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.Address = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetBeLimit(v int32) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.BeLimit = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetBindIPAddr(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.BindIPAddr = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetBrowsable(v bool) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.Browsable = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetBucketInfos(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.BucketInfos = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetBucketsStub(v bool) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.BucketsStub = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetBypassCacheRead(v bool) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.BypassCacheRead = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetCacheMode(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.CacheMode = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetClientSideCmk(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.ClientSideCmk = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetClientSideEncryption(v bool) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.ClientSideEncryption = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetDirectIO(v bool) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.DirectIO = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetDiskId(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.DiskId = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetDiskType(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.DiskType = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetDownloadLimit(v int32) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.DownloadLimit = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetDownloadQueue(v int64) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.DownloadQueue = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetDownloadRate(v int64) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.DownloadRate = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetEnabled(v bool) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.Enabled = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetExpressSyncId(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.ExpressSyncId = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetFastReclaim(v bool) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.FastReclaim = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetFeLimit(v int32) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.FeLimit = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetFileNumLimit(v int64) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.FileNumLimit = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetFsSizeLimit(v int64) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.FsSizeLimit = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetHighWatermark(v int32) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.HighWatermark = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetIgnoreDelete(v bool) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.IgnoreDelete = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetInPlace(v bool) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.InPlace = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetInRate(v int64) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.InRate = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetIndexId(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.IndexId = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetKmsRotatePeriod(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.KmsRotatePeriod = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetLagPeriod(v int64) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.LagPeriod = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetLocalPath(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.LocalPath = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetLowWatermark(v int32) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.LowWatermark = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetMnsHealth(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.MnsHealth = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetName(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.Name = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetNfsV4Optimization(v bool) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.NfsV4Optimization = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetNoPartition(v bool) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.NoPartition = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetObsoleteBuckets(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.ObsoleteBuckets = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetOssBucketName(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.OssBucketName = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetOssBucketRegionId(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.OssBucketRegionId = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetOssBucketSsl(v bool) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.OssBucketSsl = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetOssEndpoint(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.OssEndpoint = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetOssHealth(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.OssHealth = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetOssUsed(v int64) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.OssUsed = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetOutRate(v int64) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.OutRate = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetPartialSyncPaths(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.PartialSyncPaths = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetPathPrefix(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.PathPrefix = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetPollingInterval(v int32) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.PollingInterval = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetProtocol(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.Protocol = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetRemainingMetaSpace(v int64) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.RemainingMetaSpace = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetRemoteSync(v bool) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.RemoteSync = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetRemoteSyncDownload(v bool) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.RemoteSyncDownload = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetRoClientList(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.RoClientList = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetRoUserList(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.RoUserList = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetRwClientList(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.RwClientList = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetRwUserList(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.RwUserList = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetServerSideAlgorithm(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.ServerSideAlgorithm = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetServerSideCmk(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.ServerSideCmk = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetServerSideEncryption(v bool) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.ServerSideEncryption = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetSize(v int64) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.Size = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetSquash(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.Squash = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetState(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.State = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetStatus(v string) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.Status = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetSupportArchive(v bool) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.SupportArchive = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetSyncProgress(v int32) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.SyncProgress = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetThrottling(v bool) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.Throttling = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetTotalDownload(v int64) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.TotalDownload = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetTotalUpload(v int64) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.TotalUpload = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetTransferAcceleration(v bool) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.TransferAcceleration = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetUploadQueue(v int64) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.UploadQueue = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetUsed(v int64) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.Used = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) SetWindowsAcl(v bool) *DescribeGatewayFileSharesResponseBodyFileSharesFileShare {
	s.WindowsAcl = &v
	return s
}

func (s *DescribeGatewayFileSharesResponseBodyFileSharesFileShare) Validate() error {
	return dara.Validate(s)
}

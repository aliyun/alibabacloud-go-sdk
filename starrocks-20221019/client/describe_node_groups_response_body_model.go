// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeNodeGroupsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *DescribeNodeGroupsResponseBody
	GetAccessDeniedDetail() *string
	SetData(v []*DescribeNodeGroupsResponseBodyData) *DescribeNodeGroupsResponseBody
	GetData() []*DescribeNodeGroupsResponseBodyData
	SetErrCode(v string) *DescribeNodeGroupsResponseBody
	GetErrCode() *string
	SetErrMessage(v string) *DescribeNodeGroupsResponseBody
	GetErrMessage() *string
	SetHttpStatusCode(v int32) *DescribeNodeGroupsResponseBody
	GetHttpStatusCode() *int32
	SetRequestId(v string) *DescribeNodeGroupsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeNodeGroupsResponseBody
	GetSuccess() *bool
	SetTotal(v int32) *DescribeNodeGroupsResponseBody
	GetTotal() *int32
}

type DescribeNodeGroupsResponseBody struct {
	// The details of the access denial.
	//
	// example:
	//
	// {     "PolicyType": "AccountLevelIdentityBasedPolicy",     "AuthPrincipalOwnerId": "xxx",     "EncodedDiagnosticMessage": "xxx",     "AuthPrincipalType": "xxx",     "AuthPrincipalDisplayName": "xxx",     "NoPermissionType": "ImplicitDeny",     "AuthAction": "sr:xxx"   }
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The returned data.
	Data []*DescribeNodeGroupsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The error code.
	//
	// example:
	//
	// InvalidParams
	ErrCode *string `json:"ErrCode,omitempty" xml:"ErrCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// Invalid params: [instance not exists].
	ErrMessage *string `json:"ErrMessage,omitempty" xml:"ErrMessage,omitempty"`
	// The HTTP status code of the request.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The request ID.
	//
	// example:
	//
	// F285E0EC-E928-5E0B-B2C3-7F3FE42F2BE5
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of query results.
	//
	// example:
	//
	// 100
	Total *int32 `json:"Total,omitempty" xml:"Total,omitempty"`
}

func (s DescribeNodeGroupsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeNodeGroupsResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeNodeGroupsResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *DescribeNodeGroupsResponseBody) GetData() []*DescribeNodeGroupsResponseBodyData {
	return s.Data
}

func (s *DescribeNodeGroupsResponseBody) GetErrCode() *string {
	return s.ErrCode
}

func (s *DescribeNodeGroupsResponseBody) GetErrMessage() *string {
	return s.ErrMessage
}

func (s *DescribeNodeGroupsResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DescribeNodeGroupsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeNodeGroupsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeNodeGroupsResponseBody) GetTotal() *int32 {
	return s.Total
}

func (s *DescribeNodeGroupsResponseBody) SetAccessDeniedDetail(v string) *DescribeNodeGroupsResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *DescribeNodeGroupsResponseBody) SetData(v []*DescribeNodeGroupsResponseBodyData) *DescribeNodeGroupsResponseBody {
	s.Data = v
	return s
}

func (s *DescribeNodeGroupsResponseBody) SetErrCode(v string) *DescribeNodeGroupsResponseBody {
	s.ErrCode = &v
	return s
}

func (s *DescribeNodeGroupsResponseBody) SetErrMessage(v string) *DescribeNodeGroupsResponseBody {
	s.ErrMessage = &v
	return s
}

func (s *DescribeNodeGroupsResponseBody) SetHttpStatusCode(v int32) *DescribeNodeGroupsResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DescribeNodeGroupsResponseBody) SetRequestId(v string) *DescribeNodeGroupsResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeNodeGroupsResponseBody) SetSuccess(v bool) *DescribeNodeGroupsResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeNodeGroupsResponseBody) SetTotal(v int32) *DescribeNodeGroupsResponseBody {
	s.Total = &v
	return s
}

func (s *DescribeNodeGroupsResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeNodeGroupsResponseBodyData struct {
	// The account status. Valid values:
	//
	// - NORMAL: The account is in a normal state.
	//
	// - OVERDUE: The account has an overdue payment.
	//
	// example:
	//
	// OVERDUE
	AccountStatus *string `json:"AccountStatus,omitempty" xml:"AccountStatus,omitempty"`
	// The architecture of the compute group. Valid values:
	//
	// - onEci: Deployed based on Elastic Container Instance (ECI).
	//
	// - onECS: Deployed based on Elastic Compute Service (ECS).
	//
	// - onBareMetal: Deployed based on a bare metal resource pool.
	//
	// example:
	//
	// onEci
	Architecture *string `json:"Architecture,omitempty" xml:"Architecture,omitempty"`
	// The time when the compute group was created. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1742179008000
	BeginTime *int64 `json:"BeginTime,omitempty" xml:"BeginTime,omitempty"`
	// The ID of the instance associated with the bill. For the default compute groups (the FE compute group and the default BE compute group), the value is the instance ID. Otherwise, the value is the compute group ID.
	//
	// example:
	//
	// c-96f3bc7f04b2****
	BillingInstanceId *string `json:"BillingInstanceId,omitempty" xml:"BillingInstanceId,omitempty"`
	// The commodity code.
	//
	// example:
	//
	// emapreduce_starrockspost_public_cn
	CommodityCode *string `json:"CommodityCode,omitempty" xml:"CommodityCode,omitempty"`
	// The compute group type. Valid values:
	//
	// - FE
	//
	// - BE
	//
	// - CN
	//
	// - OBSERVER
	//
	// - AGENT
	//
	// example:
	//
	// FE
	ComponentType *string `json:"ComponentType,omitempty" xml:"ComponentType,omitempty"`
	// The number of compute units (CUs). A CU is the basic metering unit of the service. One CU consists of one CPU core and 4 GiB of memory. When SpecType is set to memory-enhanced instance family, one CU consists of one CPU core and 8 GiB of memory.
	//
	// example:
	//
	// 1
	Cu *int32 `json:"Cu,omitempty" xml:"Cu,omitempty"`
	// Indicates whether the compute group is the default compute group.
	//
	// example:
	//
	// true
	DefaultGroup *bool `json:"DefaultGroup,omitempty" xml:"DefaultGroup,omitempty"`
	// The description of the compute group.
	//
	// example:
	//
	// ETL compute group
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The number of disks.
	//
	// example:
	//
	// 1
	DiskNumber *int32 `json:"DiskNumber,omitempty" xml:"DiskNumber,omitempty"`
	// The number of elastic nodes.
	//
	// example:
	//
	// 3
	ElasticNodeNumber *int32 `json:"ElasticNodeNumber,omitempty" xml:"ElasticNodeNumber,omitempty"`
	// Indicates whether public network access is enabled.
	//
	// example:
	//
	// false
	EnablePublicNetwork *bool `json:"EnablePublicNetwork,omitempty" xml:"EnablePublicNetwork,omitempty"`
	// The endpoint of the compute group.
	//
	// example:
	//
	// be-c-79b0bb9f58ef****-internal.starrocks.aliyuncs.com
	Endpoint *string `json:"Endpoint,omitempty" xml:"Endpoint,omitempty"`
	// The time when the compute group expires. The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1742179008000
	ExpireTime *int64 `json:"ExpireTime,omitempty" xml:"ExpireTime,omitempty"`
	// The HTTP port of the compute group.
	//
	// example:
	//
	// 8030
	HttpPort *int32 `json:"HttpPort,omitempty" xml:"HttpPort,omitempty"`
	// The instance ID.
	//
	// example:
	//
	// c-96f3bc7f04b2****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The local SSD instance type of the node group. This value is valid only when the compute group is deployed based on ECS instances and SpecType is set to localSSD or bigData.
	//
	// example:
	//
	// local_ssd_4_4xlarge
	LocalStorageInstanceType *string `json:"LocalStorageInstanceType,omitempty" xml:"LocalStorageInstanceType,omitempty"`
	// The ratio of memory size to the number of CUs. The value is 8 when SpecType is set to memory-enhanced instance family, and 4 for other specification types.
	//
	// example:
	//
	// 4
	MemoryCpuRatio *int32 `json:"MemoryCpuRatio,omitempty" xml:"MemoryCpuRatio,omitempty"`
	// The compute group ID.
	//
	// example:
	//
	// ng-5e2ba600fee3****
	NodeGroupId *string `json:"NodeGroupId,omitempty" xml:"NodeGroupId,omitempty"`
	// The compute group name.
	//
	// example:
	//
	// ng_1
	NodeGroupName *string `json:"NodeGroupName,omitempty" xml:"NodeGroupName,omitempty"`
	// The information about the nodes in the compute group.
	NodeInfo []*DescribeNodeGroupsResponseBodyDataNodeInfo `json:"NodeInfo,omitempty" xml:"NodeInfo,omitempty" type:"Repeated"`
	// The billing method. Valid values:
	//
	// <ol>
	//
	// <li>prePaid: subscription.</li>
	//
	// <li>postPaid: pay-as-you-go.</li>
	//
	// </ol>
	//
	// example:
	//
	// prePaid
	PayType *string `json:"PayType,omitempty" xml:"PayType,omitempty"`
	// The public IP address. This parameter has a value only when EnablePublicNetwork is set to true.
	//
	// example:
	//
	// fe-c-79b0bb9f58ef****.starrocks.aliyuncs.com
	PublicAddress *string `json:"PublicAddress,omitempty" xml:"PublicAddress,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The number of nodes.
	//
	// example:
	//
	// 3
	ResidentNodeNumber *int32 `json:"ResidentNodeNumber,omitempty" xml:"ResidentNodeNumber,omitempty"`
	// The running time of the compute group. Unit: seconds.
	//
	// example:
	//
	// 10000
	RunningTime *int64 `json:"RunningTime,omitempty" xml:"RunningTime,omitempty"`
	// The specification type of the compute group. Valid values:
	//
	// - standard: Standard Edition.
	//
	// - localSSD: Local SSD.
	//
	// - bigData: Large-capacity storage.
	//
	// - ramEnhanced: Memory-enhanced instance family.
	//
	// - networkEnhanced: Network-enhanced.
	//
	// example:
	//
	// standard
	SpecType *string `json:"SpecType,omitempty" xml:"SpecType,omitempty"`
	// The compute group status. Valid values:
	//
	// - UNPAID: Unpaid.
	//
	// - PAID: Paid.
	//
	// - CREATING_FAILED: Creation failed.
	//
	// - CREATING: Creating.
	//
	// - RUNNING: Running.
	//
	// - MODIFYING_CONFIG: Modifying configurations.
	//
	// - MODIFYING_TIMEZONE: Modifying the time zone.
	//
	// - ELASTIC_SCALING_OUT: Elastically scaling out.
	//
	// - ELASTIC_SCALING_IN: Elastically scaling in.
	//
	// - SCALING_OUT: Scaling out.
	//
	// - RESTARTING: Restarting.
	//
	// - SCALING_IN: Scaling in.
	//
	// - SCALING_UP: Scaling up.
	//
	// - SCALING_DOWN: Scaling down.
	//
	// - UPGRADING: Upgrading.
	//
	// - ENABLE_PUBLIC_NETWORK: Enabling public network access.
	//
	// - DISABLE_PUBLIC_NETWORK: Disabling public network access.
	//
	// - SWITCH_AZ: Switching zones.
	//
	// - DISABLE: Disabled.
	//
	// - DELETING: Deleting.
	//
	// - DELETED: Deleted.
	//
	// example:
	//
	// RUNNING
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The performance level (PL) of the cloud disk. Valid values:
	//
	// - pl0: A single disk delivers up to 10,000 random read/write IOPS.
	//
	// - pl1: A single disk delivers up to 50,000 random read/write IOPS.
	//
	// - pl2: A single disk delivers up to 100,000 random read/write IOPS.
	//
	// - pl3: A single disk delivers up to 1,000,000 random read/write IOPS.
	//
	// example:
	//
	// pl1
	StoragePerformanceLevel *string `json:"StoragePerformanceLevel,omitempty" xml:"StoragePerformanceLevel,omitempty"`
	// The storage size. Unit: GiB.
	//
	// example:
	//
	// 100
	StorageSize *int32 `json:"StorageSize,omitempty" xml:"StorageSize,omitempty"`
	// The list of tags.
	Tags []*DescribeNodeGroupsResponseBodyDataTags `json:"Tags,omitempty" xml:"Tags,omitempty" type:"Repeated"`
	// The target number of elastic nodes.
	//
	// example:
	//
	// 3
	TargetElasticNodeNumber *int32 `json:"TargetElasticNodeNumber,omitempty" xml:"TargetElasticNodeNumber,omitempty"`
	// The number of WAL disks per node in a dual-disk KV compute group.
	//
	// example:
	//
	// 1
	WalDiskNumber *int32 `json:"WalDiskNumber,omitempty" xml:"WalDiskNumber,omitempty"`
	// The ESSD performance level of the WAL disks in a dual-disk KV compute group.
	//
	// example:
	//
	// PL1
	WalStoragePerformanceLevel *string `json:"WalStoragePerformanceLevel,omitempty" xml:"WalStoragePerformanceLevel,omitempty"`
	// The capacity of a single WAL disk in a dual-disk KV compute group. Unit: GiB.
	//
	// example:
	//
	// 50
	WalStorageSize *int32 `json:"WalStorageSize,omitempty" xml:"WalStorageSize,omitempty"`
	// The zone ID.
	//
	// example:
	//
	// cn-hangzhou-i
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
	// The ID of the data storage volume bound to the current KV compute group. This parameter is returned when you query a specific KV compute group and the request includes the storage volume ID.
	//
	// example:
	//
	// 00000000-0000-0000-0000-000000000001
	DataStorageVolumeId *string `json:"dataStorageVolumeId,omitempty" xml:"dataStorageVolumeId,omitempty"`
	// Indicates whether the compute group is associated with a managed KV storage volume.
	ManagedKvStorage *bool `json:"managedKvStorage,omitempty" xml:"managedKvStorage,omitempty"`
	// The preferred zone and vSwitch for scaling out the compute group.
	PreferredScaleOutZone *DescribeNodeGroupsResponseBodyDataPreferredScaleOutZone `json:"preferredScaleOutZone,omitempty" xml:"preferredScaleOutZone,omitempty" type:"Struct"`
	// The list of zones and vSwitches available for scaling out the compute group.
	ScaleOutZones []*DescribeNodeGroupsResponseBodyDataScaleOutZones `json:"scaleOutZones,omitempty" xml:"scaleOutZones,omitempty" type:"Repeated"`
	// The ID of the WAL storage volume bound to the current KV compute group. This parameter is returned when you query a specific KV compute group and the request includes the storage volume ID.
	//
	// example:
	//
	// 00000000-0000-0000-0000-000000000002
	WalStorageVolumeId *string `json:"walStorageVolumeId,omitempty" xml:"walStorageVolumeId,omitempty"`
	// The type of the compute group. Valid values: GENERAL, KV, OLAP_INTERNAL, OLAP_LAKE, MULTIMODAL_INTERNAL, and MULTIMODAL_LAKE.
	//
	// example:
	//
	// GENERAL
	WarehouseType *string `json:"warehouseType,omitempty" xml:"warehouseType,omitempty"`
}

func (s DescribeNodeGroupsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DescribeNodeGroupsResponseBodyData) GoString() string {
	return s.String()
}

func (s *DescribeNodeGroupsResponseBodyData) GetAccountStatus() *string {
	return s.AccountStatus
}

func (s *DescribeNodeGroupsResponseBodyData) GetArchitecture() *string {
	return s.Architecture
}

func (s *DescribeNodeGroupsResponseBodyData) GetBeginTime() *int64 {
	return s.BeginTime
}

func (s *DescribeNodeGroupsResponseBodyData) GetBillingInstanceId() *string {
	return s.BillingInstanceId
}

func (s *DescribeNodeGroupsResponseBodyData) GetCommodityCode() *string {
	return s.CommodityCode
}

func (s *DescribeNodeGroupsResponseBodyData) GetComponentType() *string {
	return s.ComponentType
}

func (s *DescribeNodeGroupsResponseBodyData) GetCu() *int32 {
	return s.Cu
}

func (s *DescribeNodeGroupsResponseBodyData) GetDefaultGroup() *bool {
	return s.DefaultGroup
}

func (s *DescribeNodeGroupsResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *DescribeNodeGroupsResponseBodyData) GetDiskNumber() *int32 {
	return s.DiskNumber
}

func (s *DescribeNodeGroupsResponseBodyData) GetElasticNodeNumber() *int32 {
	return s.ElasticNodeNumber
}

func (s *DescribeNodeGroupsResponseBodyData) GetEnablePublicNetwork() *bool {
	return s.EnablePublicNetwork
}

func (s *DescribeNodeGroupsResponseBodyData) GetEndpoint() *string {
	return s.Endpoint
}

func (s *DescribeNodeGroupsResponseBodyData) GetExpireTime() *int64 {
	return s.ExpireTime
}

func (s *DescribeNodeGroupsResponseBodyData) GetHttpPort() *int32 {
	return s.HttpPort
}

func (s *DescribeNodeGroupsResponseBodyData) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeNodeGroupsResponseBodyData) GetLocalStorageInstanceType() *string {
	return s.LocalStorageInstanceType
}

func (s *DescribeNodeGroupsResponseBodyData) GetMemoryCpuRatio() *int32 {
	return s.MemoryCpuRatio
}

func (s *DescribeNodeGroupsResponseBodyData) GetNodeGroupId() *string {
	return s.NodeGroupId
}

func (s *DescribeNodeGroupsResponseBodyData) GetNodeGroupName() *string {
	return s.NodeGroupName
}

func (s *DescribeNodeGroupsResponseBodyData) GetNodeInfo() []*DescribeNodeGroupsResponseBodyDataNodeInfo {
	return s.NodeInfo
}

func (s *DescribeNodeGroupsResponseBodyData) GetPayType() *string {
	return s.PayType
}

func (s *DescribeNodeGroupsResponseBodyData) GetPublicAddress() *string {
	return s.PublicAddress
}

func (s *DescribeNodeGroupsResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeNodeGroupsResponseBodyData) GetResidentNodeNumber() *int32 {
	return s.ResidentNodeNumber
}

func (s *DescribeNodeGroupsResponseBodyData) GetRunningTime() *int64 {
	return s.RunningTime
}

func (s *DescribeNodeGroupsResponseBodyData) GetSpecType() *string {
	return s.SpecType
}

func (s *DescribeNodeGroupsResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *DescribeNodeGroupsResponseBodyData) GetStoragePerformanceLevel() *string {
	return s.StoragePerformanceLevel
}

func (s *DescribeNodeGroupsResponseBodyData) GetStorageSize() *int32 {
	return s.StorageSize
}

func (s *DescribeNodeGroupsResponseBodyData) GetTags() []*DescribeNodeGroupsResponseBodyDataTags {
	return s.Tags
}

func (s *DescribeNodeGroupsResponseBodyData) GetTargetElasticNodeNumber() *int32 {
	return s.TargetElasticNodeNumber
}

func (s *DescribeNodeGroupsResponseBodyData) GetWalDiskNumber() *int32 {
	return s.WalDiskNumber
}

func (s *DescribeNodeGroupsResponseBodyData) GetWalStoragePerformanceLevel() *string {
	return s.WalStoragePerformanceLevel
}

func (s *DescribeNodeGroupsResponseBodyData) GetWalStorageSize() *int32 {
	return s.WalStorageSize
}

func (s *DescribeNodeGroupsResponseBodyData) GetZoneId() *string {
	return s.ZoneId
}

func (s *DescribeNodeGroupsResponseBodyData) GetDataStorageVolumeId() *string {
	return s.DataStorageVolumeId
}

func (s *DescribeNodeGroupsResponseBodyData) GetManagedKvStorage() *bool {
	return s.ManagedKvStorage
}

func (s *DescribeNodeGroupsResponseBodyData) GetPreferredScaleOutZone() *DescribeNodeGroupsResponseBodyDataPreferredScaleOutZone {
	return s.PreferredScaleOutZone
}

func (s *DescribeNodeGroupsResponseBodyData) GetScaleOutZones() []*DescribeNodeGroupsResponseBodyDataScaleOutZones {
	return s.ScaleOutZones
}

func (s *DescribeNodeGroupsResponseBodyData) GetWalStorageVolumeId() *string {
	return s.WalStorageVolumeId
}

func (s *DescribeNodeGroupsResponseBodyData) GetWarehouseType() *string {
	return s.WarehouseType
}

func (s *DescribeNodeGroupsResponseBodyData) SetAccountStatus(v string) *DescribeNodeGroupsResponseBodyData {
	s.AccountStatus = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetArchitecture(v string) *DescribeNodeGroupsResponseBodyData {
	s.Architecture = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetBeginTime(v int64) *DescribeNodeGroupsResponseBodyData {
	s.BeginTime = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetBillingInstanceId(v string) *DescribeNodeGroupsResponseBodyData {
	s.BillingInstanceId = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetCommodityCode(v string) *DescribeNodeGroupsResponseBodyData {
	s.CommodityCode = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetComponentType(v string) *DescribeNodeGroupsResponseBodyData {
	s.ComponentType = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetCu(v int32) *DescribeNodeGroupsResponseBodyData {
	s.Cu = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetDefaultGroup(v bool) *DescribeNodeGroupsResponseBodyData {
	s.DefaultGroup = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetDescription(v string) *DescribeNodeGroupsResponseBodyData {
	s.Description = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetDiskNumber(v int32) *DescribeNodeGroupsResponseBodyData {
	s.DiskNumber = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetElasticNodeNumber(v int32) *DescribeNodeGroupsResponseBodyData {
	s.ElasticNodeNumber = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetEnablePublicNetwork(v bool) *DescribeNodeGroupsResponseBodyData {
	s.EnablePublicNetwork = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetEndpoint(v string) *DescribeNodeGroupsResponseBodyData {
	s.Endpoint = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetExpireTime(v int64) *DescribeNodeGroupsResponseBodyData {
	s.ExpireTime = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetHttpPort(v int32) *DescribeNodeGroupsResponseBodyData {
	s.HttpPort = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetInstanceId(v string) *DescribeNodeGroupsResponseBodyData {
	s.InstanceId = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetLocalStorageInstanceType(v string) *DescribeNodeGroupsResponseBodyData {
	s.LocalStorageInstanceType = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetMemoryCpuRatio(v int32) *DescribeNodeGroupsResponseBodyData {
	s.MemoryCpuRatio = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetNodeGroupId(v string) *DescribeNodeGroupsResponseBodyData {
	s.NodeGroupId = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetNodeGroupName(v string) *DescribeNodeGroupsResponseBodyData {
	s.NodeGroupName = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetNodeInfo(v []*DescribeNodeGroupsResponseBodyDataNodeInfo) *DescribeNodeGroupsResponseBodyData {
	s.NodeInfo = v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetPayType(v string) *DescribeNodeGroupsResponseBodyData {
	s.PayType = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetPublicAddress(v string) *DescribeNodeGroupsResponseBodyData {
	s.PublicAddress = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetRegionId(v string) *DescribeNodeGroupsResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetResidentNodeNumber(v int32) *DescribeNodeGroupsResponseBodyData {
	s.ResidentNodeNumber = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetRunningTime(v int64) *DescribeNodeGroupsResponseBodyData {
	s.RunningTime = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetSpecType(v string) *DescribeNodeGroupsResponseBodyData {
	s.SpecType = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetStatus(v string) *DescribeNodeGroupsResponseBodyData {
	s.Status = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetStoragePerformanceLevel(v string) *DescribeNodeGroupsResponseBodyData {
	s.StoragePerformanceLevel = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetStorageSize(v int32) *DescribeNodeGroupsResponseBodyData {
	s.StorageSize = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetTags(v []*DescribeNodeGroupsResponseBodyDataTags) *DescribeNodeGroupsResponseBodyData {
	s.Tags = v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetTargetElasticNodeNumber(v int32) *DescribeNodeGroupsResponseBodyData {
	s.TargetElasticNodeNumber = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetWalDiskNumber(v int32) *DescribeNodeGroupsResponseBodyData {
	s.WalDiskNumber = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetWalStoragePerformanceLevel(v string) *DescribeNodeGroupsResponseBodyData {
	s.WalStoragePerformanceLevel = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetWalStorageSize(v int32) *DescribeNodeGroupsResponseBodyData {
	s.WalStorageSize = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetZoneId(v string) *DescribeNodeGroupsResponseBodyData {
	s.ZoneId = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetDataStorageVolumeId(v string) *DescribeNodeGroupsResponseBodyData {
	s.DataStorageVolumeId = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetManagedKvStorage(v bool) *DescribeNodeGroupsResponseBodyData {
	s.ManagedKvStorage = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetPreferredScaleOutZone(v *DescribeNodeGroupsResponseBodyDataPreferredScaleOutZone) *DescribeNodeGroupsResponseBodyData {
	s.PreferredScaleOutZone = v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetScaleOutZones(v []*DescribeNodeGroupsResponseBodyDataScaleOutZones) *DescribeNodeGroupsResponseBodyData {
	s.ScaleOutZones = v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetWalStorageVolumeId(v string) *DescribeNodeGroupsResponseBodyData {
	s.WalStorageVolumeId = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) SetWarehouseType(v string) *DescribeNodeGroupsResponseBodyData {
	s.WarehouseType = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyData) Validate() error {
	if s.NodeInfo != nil {
		for _, item := range s.NodeInfo {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Tags != nil {
		for _, item := range s.Tags {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PreferredScaleOutZone != nil {
		if err := s.PreferredScaleOutZone.Validate(); err != nil {
			return err
		}
	}
	if s.ScaleOutZones != nil {
		for _, item := range s.ScaleOutZones {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeNodeGroupsResponseBodyDataNodeInfo struct {
	// The node ID.
	//
	// example:
	//
	// cn-e1733d44-0
	NodeId *string `json:"NodeId,omitempty" xml:"NodeId,omitempty"`
}

func (s DescribeNodeGroupsResponseBodyDataNodeInfo) String() string {
	return dara.Prettify(s)
}

func (s DescribeNodeGroupsResponseBodyDataNodeInfo) GoString() string {
	return s.String()
}

func (s *DescribeNodeGroupsResponseBodyDataNodeInfo) GetNodeId() *string {
	return s.NodeId
}

func (s *DescribeNodeGroupsResponseBodyDataNodeInfo) SetNodeId(v string) *DescribeNodeGroupsResponseBodyDataNodeInfo {
	s.NodeId = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyDataNodeInfo) Validate() error {
	return dara.Validate(s)
}

type DescribeNodeGroupsResponseBodyDataTags struct {
	// The tag key.
	//
	// example:
	//
	// k1
	Key *string `json:"Key,omitempty" xml:"Key,omitempty"`
	// The tag value.
	//
	// example:
	//
	// v1
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s DescribeNodeGroupsResponseBodyDataTags) String() string {
	return dara.Prettify(s)
}

func (s DescribeNodeGroupsResponseBodyDataTags) GoString() string {
	return s.String()
}

func (s *DescribeNodeGroupsResponseBodyDataTags) GetKey() *string {
	return s.Key
}

func (s *DescribeNodeGroupsResponseBodyDataTags) GetValue() *string {
	return s.Value
}

func (s *DescribeNodeGroupsResponseBodyDataTags) SetKey(v string) *DescribeNodeGroupsResponseBodyDataTags {
	s.Key = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyDataTags) SetValue(v string) *DescribeNodeGroupsResponseBodyDataTags {
	s.Value = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyDataTags) Validate() error {
	return dara.Validate(s)
}

type DescribeNodeGroupsResponseBodyDataPreferredScaleOutZone struct {
	// The vSwitch ID.
	//
	// example:
	//
	// vsw-example-k
	VswId *string `json:"vswId,omitempty" xml:"vswId,omitempty"`
	// The zone ID.
	//
	// example:
	//
	// cn-hangzhou-k
	ZoneId *string `json:"zoneId,omitempty" xml:"zoneId,omitempty"`
}

func (s DescribeNodeGroupsResponseBodyDataPreferredScaleOutZone) String() string {
	return dara.Prettify(s)
}

func (s DescribeNodeGroupsResponseBodyDataPreferredScaleOutZone) GoString() string {
	return s.String()
}

func (s *DescribeNodeGroupsResponseBodyDataPreferredScaleOutZone) GetVswId() *string {
	return s.VswId
}

func (s *DescribeNodeGroupsResponseBodyDataPreferredScaleOutZone) GetZoneId() *string {
	return s.ZoneId
}

func (s *DescribeNodeGroupsResponseBodyDataPreferredScaleOutZone) SetVswId(v string) *DescribeNodeGroupsResponseBodyDataPreferredScaleOutZone {
	s.VswId = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyDataPreferredScaleOutZone) SetZoneId(v string) *DescribeNodeGroupsResponseBodyDataPreferredScaleOutZone {
	s.ZoneId = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyDataPreferredScaleOutZone) Validate() error {
	return dara.Validate(s)
}

type DescribeNodeGroupsResponseBodyDataScaleOutZones struct {
	// The vSwitch ID.
	//
	// example:
	//
	// vsw-example-k
	VswId *string `json:"vswId,omitempty" xml:"vswId,omitempty"`
	// The zone ID.
	//
	// example:
	//
	// cn-hangzhou-k
	ZoneId *string `json:"zoneId,omitempty" xml:"zoneId,omitempty"`
}

func (s DescribeNodeGroupsResponseBodyDataScaleOutZones) String() string {
	return dara.Prettify(s)
}

func (s DescribeNodeGroupsResponseBodyDataScaleOutZones) GoString() string {
	return s.String()
}

func (s *DescribeNodeGroupsResponseBodyDataScaleOutZones) GetVswId() *string {
	return s.VswId
}

func (s *DescribeNodeGroupsResponseBodyDataScaleOutZones) GetZoneId() *string {
	return s.ZoneId
}

func (s *DescribeNodeGroupsResponseBodyDataScaleOutZones) SetVswId(v string) *DescribeNodeGroupsResponseBodyDataScaleOutZones {
	s.VswId = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyDataScaleOutZones) SetZoneId(v string) *DescribeNodeGroupsResponseBodyDataScaleOutZones {
	s.ZoneId = &v
	return s
}

func (s *DescribeNodeGroupsResponseBodyDataScaleOutZones) Validate() error {
	return dara.Validate(s)
}

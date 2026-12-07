// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetProjectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetProjectResponseBodyData) *GetProjectResponseBody
	GetData() *GetProjectResponseBodyData
	SetErrorCode(v string) *GetProjectResponseBody
	GetErrorCode() *string
	SetErrorMsg(v string) *GetProjectResponseBody
	GetErrorMsg() *string
	SetHttpCode(v int32) *GetProjectResponseBody
	GetHttpCode() *int32
	SetRequestId(v string) *GetProjectResponseBody
	GetRequestId() *string
}

type GetProjectResponseBody struct {
	// The response result.
	Data *GetProjectResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The error code.
	//
	// example:
	//
	// OBJECT_NOT_EXIST
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message.
	//
	// example:
	//
	// This object does not exist.
	ErrorMsg *string `json:"errorMsg,omitempty" xml:"errorMsg,omitempty"`
	// The HTTP status code.
	//
	// - 1xx: Informational response. The request was received and is being processed.
	//
	// - 2xx: Success. The request action was successfully received, understood, and accepted by the server.
	//
	// - 3xx: Redirection. The request was redirected, and further action is required to complete it.
	//
	// - 4xx: Client error. The request contains invalid parameters or bad syntax, or the specific request conditions cannot be met.
	//
	// - 5xx: Server error. The server failed to fulfill the request due to other reasons.
	//
	// example:
	//
	// 200
	HttpCode *int32 `json:"httpCode,omitempty" xml:"httpCode,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0b87b7b316643495896551555e855b
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetProjectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetProjectResponseBody) GoString() string {
	return s.String()
}

func (s *GetProjectResponseBody) GetData() *GetProjectResponseBodyData {
	return s.Data
}

func (s *GetProjectResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetProjectResponseBody) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *GetProjectResponseBody) GetHttpCode() *int32 {
	return s.HttpCode
}

func (s *GetProjectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetProjectResponseBody) SetData(v *GetProjectResponseBodyData) *GetProjectResponseBody {
	s.Data = v
	return s
}

func (s *GetProjectResponseBody) SetErrorCode(v string) *GetProjectResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *GetProjectResponseBody) SetErrorMsg(v string) *GetProjectResponseBody {
	s.ErrorMsg = &v
	return s
}

func (s *GetProjectResponseBody) SetHttpCode(v int32) *GetProjectResponseBody {
	s.HttpCode = &v
	return s
}

func (s *GetProjectResponseBody) SetRequestId(v string) *GetProjectResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetProjectResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetProjectResponseBodyData struct {
	// The project description.
	//
	// example:
	//
	// BI_Analysis
	Comment *string `json:"comment,omitempty" xml:"comment,omitempty"`
	// The total storage capacity.
	//
	// Indicates the current storage size of the project. This storage size is consistent with the metering caliber, which is the logical storage size after compression collected at the project level.
	//
	// example:
	//
	// 16489027
	CostStorage *string `json:"costStorage,omitempty" xml:"costStorage,omitempty"`
	// The creation time.
	//
	// The value is a UNIX timestamp in milliseconds.
	//
	// example:
	//
	// 1704380838000
	CreatedTime *int64 `json:"createdTime,omitempty" xml:"createdTime,omitempty"`
	// The default compute quota.
	//
	// Used to allocate compute resources. If no compute quota is specified, jobs initiated in this project consume resources from the default quota. For more information about compute resource usage, see <props="china">[Use of computing resources](https://www.alibabacloud.com/help/en/maxcompute/user-guide/use-of-computing-resources)
	//
	// <props="intl">[Use of computing resources](https://www.alibabacloud.com/help/zh/maxcompute/user-guide/use-of-computing-resources).
	//
	// example:
	//
	// os_PayAsYouGoQuota
	DefaultQuota *string `json:"defaultQuota,omitempty" xml:"defaultQuota,omitempty"`
	// The IP address whitelist.
	IpWhiteList *GetProjectResponseBodyDataIpWhiteList `json:"ipWhiteList,omitempty" xml:"ipWhiteList,omitempty" type:"Struct"`
	// The name of the project.
	//
	// example:
	//
	// odps_project
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The account information of the project owner.
	//
	// example:
	//
	// ALIYUN$odps****@aliyunid.com
	Owner *string `json:"owner,omitempty" xml:"owner,omitempty"`
	// The billing method of the default compute quota.
	//
	// example:
	//
	// PayAsYouGo
	ProductType *string `json:"productType,omitempty" xml:"productType,omitempty"`
	// The basic properties of the project.
	Properties *GetProjectResponseBodyDataProperties `json:"properties,omitempty" xml:"properties,omitempty" type:"Struct"`
	// The region ID.
	//
	// example:
	//
	// cn-beijing
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
	// The instance ID and billing method of the default compute quota.
	SaleTag *GetProjectResponseBodyDataSaleTag `json:"saleTag,omitempty" xml:"saleTag,omitempty" type:"Struct"`
	// The permission properties.
	SecurityProperties *GetProjectResponseBodyDataSecurityProperties `json:"securityProperties,omitempty" xml:"securityProperties,omitempty" type:"Struct"`
	// The project status. Valid values:
	//
	// - **AVAILABLE**: Normal.
	//
	// - **READONLY**: Read-only.
	//
	// - **FROZEN**: Frozen.
	//
	// - **DELETING**: Deleting.
	//
	// example:
	//
	// AVAILABLE
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The list of members who have the `Super_Administrator` role in the project.
	SuperAdmins []*string `json:"superAdmins,omitempty" xml:"superAdmins,omitempty" type:"Repeated"`
	// Specifies whether schema-based storage is supported.
	//
	// MaxCompute supports schemas, which are located under projects and used to categorize objects such as tables, resources, and UDFs. A project can contain multiple schemas. For more information, see <props="china">[Schema-related operations](https://www.alibabacloud.com/help/en/maxcompute/user-guide/schema-related-operations)
	//
	// <props="intl">[Schema-related operations](https://www.alibabacloud.com/help/zh/maxcompute/user-guide/schema-related-operations).
	//
	// example:
	//
	// true
	ThreeTierModel *bool `json:"threeTierModel,omitempty" xml:"threeTierModel,omitempty"`
	// The project type. Valid values:
	//
	// - **managed**: Internal project.
	//
	// - **external**: External project.
	//
	// example:
	//
	// managed
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s GetProjectResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetProjectResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetProjectResponseBodyData) GetComment() *string {
	return s.Comment
}

func (s *GetProjectResponseBodyData) GetCostStorage() *string {
	return s.CostStorage
}

func (s *GetProjectResponseBodyData) GetCreatedTime() *int64 {
	return s.CreatedTime
}

func (s *GetProjectResponseBodyData) GetDefaultQuota() *string {
	return s.DefaultQuota
}

func (s *GetProjectResponseBodyData) GetIpWhiteList() *GetProjectResponseBodyDataIpWhiteList {
	return s.IpWhiteList
}

func (s *GetProjectResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetProjectResponseBodyData) GetOwner() *string {
	return s.Owner
}

func (s *GetProjectResponseBodyData) GetProductType() *string {
	return s.ProductType
}

func (s *GetProjectResponseBodyData) GetProperties() *GetProjectResponseBodyDataProperties {
	return s.Properties
}

func (s *GetProjectResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *GetProjectResponseBodyData) GetSaleTag() *GetProjectResponseBodyDataSaleTag {
	return s.SaleTag
}

func (s *GetProjectResponseBodyData) GetSecurityProperties() *GetProjectResponseBodyDataSecurityProperties {
	return s.SecurityProperties
}

func (s *GetProjectResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetProjectResponseBodyData) GetSuperAdmins() []*string {
	return s.SuperAdmins
}

func (s *GetProjectResponseBodyData) GetThreeTierModel() *bool {
	return s.ThreeTierModel
}

func (s *GetProjectResponseBodyData) GetType() *string {
	return s.Type
}

func (s *GetProjectResponseBodyData) SetComment(v string) *GetProjectResponseBodyData {
	s.Comment = &v
	return s
}

func (s *GetProjectResponseBodyData) SetCostStorage(v string) *GetProjectResponseBodyData {
	s.CostStorage = &v
	return s
}

func (s *GetProjectResponseBodyData) SetCreatedTime(v int64) *GetProjectResponseBodyData {
	s.CreatedTime = &v
	return s
}

func (s *GetProjectResponseBodyData) SetDefaultQuota(v string) *GetProjectResponseBodyData {
	s.DefaultQuota = &v
	return s
}

func (s *GetProjectResponseBodyData) SetIpWhiteList(v *GetProjectResponseBodyDataIpWhiteList) *GetProjectResponseBodyData {
	s.IpWhiteList = v
	return s
}

func (s *GetProjectResponseBodyData) SetName(v string) *GetProjectResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetProjectResponseBodyData) SetOwner(v string) *GetProjectResponseBodyData {
	s.Owner = &v
	return s
}

func (s *GetProjectResponseBodyData) SetProductType(v string) *GetProjectResponseBodyData {
	s.ProductType = &v
	return s
}

func (s *GetProjectResponseBodyData) SetProperties(v *GetProjectResponseBodyDataProperties) *GetProjectResponseBodyData {
	s.Properties = v
	return s
}

func (s *GetProjectResponseBodyData) SetRegionId(v string) *GetProjectResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *GetProjectResponseBodyData) SetSaleTag(v *GetProjectResponseBodyDataSaleTag) *GetProjectResponseBodyData {
	s.SaleTag = v
	return s
}

func (s *GetProjectResponseBodyData) SetSecurityProperties(v *GetProjectResponseBodyDataSecurityProperties) *GetProjectResponseBodyData {
	s.SecurityProperties = v
	return s
}

func (s *GetProjectResponseBodyData) SetStatus(v string) *GetProjectResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetProjectResponseBodyData) SetSuperAdmins(v []*string) *GetProjectResponseBodyData {
	s.SuperAdmins = v
	return s
}

func (s *GetProjectResponseBodyData) SetThreeTierModel(v bool) *GetProjectResponseBodyData {
	s.ThreeTierModel = &v
	return s
}

func (s *GetProjectResponseBodyData) SetType(v string) *GetProjectResponseBodyData {
	s.Type = &v
	return s
}

func (s *GetProjectResponseBodyData) Validate() error {
	if s.IpWhiteList != nil {
		if err := s.IpWhiteList.Validate(); err != nil {
			return err
		}
	}
	if s.Properties != nil {
		if err := s.Properties.Validate(); err != nil {
			return err
		}
	}
	if s.SaleTag != nil {
		if err := s.SaleTag.Validate(); err != nil {
			return err
		}
	}
	if s.SecurityProperties != nil {
		if err := s.SecurityProperties.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetProjectResponseBodyDataIpWhiteList struct {
	// The IP address whitelist for the Internet and Alibaba Cloud service interconnection network.
	//
	// > If only the IP address whitelist for the Internet and Alibaba Cloud service interconnection network is configured, access over the Internet and Alibaba Cloud service interconnection network is restricted by the configuration, and all access over VPCs is denied.
	//
	// example:
	//
	// 10.88.111.3
	IpList *string `json:"ipList,omitempty" xml:"ipList,omitempty"`
	// The list of PrivateLink endpoint IDs that are allowed to access the project. Separate multiple IDs with commas.
	//
	// example:
	//
	// ep-example1,ep-example2
	PvlIdList *string `json:"pvlIdList,omitempty" xml:"pvlIdList,omitempty"`
	// The IP address whitelist for VPCs.
	//
	// > If only the IP address whitelist for VPCs is configured, access over VPCs is restricted by the configuration, and all access over the Internet and Alibaba Cloud service interconnection network is denied.
	//
	// example:
	//
	// 10.88.111.3
	VpcIpList *string `json:"vpcIpList,omitempty" xml:"vpcIpList,omitempty"`
}

func (s GetProjectResponseBodyDataIpWhiteList) String() string {
	return dara.Prettify(s)
}

func (s GetProjectResponseBodyDataIpWhiteList) GoString() string {
	return s.String()
}

func (s *GetProjectResponseBodyDataIpWhiteList) GetIpList() *string {
	return s.IpList
}

func (s *GetProjectResponseBodyDataIpWhiteList) GetPvlIdList() *string {
	return s.PvlIdList
}

func (s *GetProjectResponseBodyDataIpWhiteList) GetVpcIpList() *string {
	return s.VpcIpList
}

func (s *GetProjectResponseBodyDataIpWhiteList) SetIpList(v string) *GetProjectResponseBodyDataIpWhiteList {
	s.IpList = &v
	return s
}

func (s *GetProjectResponseBodyDataIpWhiteList) SetPvlIdList(v string) *GetProjectResponseBodyDataIpWhiteList {
	s.PvlIdList = &v
	return s
}

func (s *GetProjectResponseBodyDataIpWhiteList) SetVpcIpList(v string) *GetProjectResponseBodyDataIpWhiteList {
	s.VpcIpList = &v
	return s
}

func (s *GetProjectResponseBodyDataIpWhiteList) Validate() error {
	return dara.Validate(s)
}

type GetProjectResponseBodyDataProperties struct {
	// Specifies whether full table scans are allowed in the project. Full table scans consume a large amount of resources. To improve processing efficiency, this feature is disabled by default.
	//
	// example:
	//
	// false
	AllowFullScan *bool `json:"allowFullScan,omitempty" xml:"allowFullScan,omitempty"`
	// The quota for automatic materialized views, in GB.
	//
	// example:
	//
	// 0
	AutoMvQuotaGb *int64 `json:"autoMvQuotaGb,omitempty" xml:"autoMvQuotaGb,omitempty"`
	// The parent group of the Data Transmission EPS resource group attached to the project. You can ignore this parameter.
	//
	// example:
	//
	// Default_p
	ElderTunnelQuota *string `json:"elderTunnelQuota,omitempty" xml:"elderTunnelQuota,omitempty"`
	// Specifies whether automatic materialized views are enabled.
	//
	// example:
	//
	// true
	EnableAutoMv *bool `json:"enableAutoMv,omitempty" xml:"enableAutoMv,omitempty"`
	// Specifies whether data masking is enabled.
	//
	// example:
	//
	// true
	EnableDataMasking *bool `json:"enableDataMasking,omitempty" xml:"enableDataMasking,omitempty"`
	// Specifies whether the DECIMAL data type of MaxCompute V2.0 is enabled for the project.
	//
	// example:
	//
	// true
	EnableDecimal2 *bool `json:"enableDecimal2,omitempty" xml:"enableDecimal2,omitempty"`
	// Specifies whether disaster recovery is enabled.
	//
	// example:
	//
	// true
	EnableDr *bool `json:"enableDr,omitempty" xml:"enableDr,omitempty"`
	// Specifies whether the foreign table cache is forcibly enabled.
	//
	// example:
	//
	// true
	EnableFdcCacheForce *bool `json:"enableFdcCacheForce,omitempty" xml:"enableFdcCacheForce,omitempty"`
	// Specifies whether <props="china">[tiered storage](https://www.alibabacloud.com/help/en/maxcompute/user-guide/tiered-storage)
	//
	// <props="intl">[tiered storage](https://www.alibabacloud.com/help/zh/maxcompute/user-guide/tiered-storage) is enabled.
	//
	// example:
	//
	// true
	EnableTieredStorage *bool `json:"enableTieredStorage,omitempty" xml:"enableTieredStorage,omitempty"`
	// Specifies whether routing for the Data Transmission EPS resource group is enabled.
	//
	// - true: Data Transmission Service tasks submitted by default in this project use the bound Data Transmission EPS resource group.
	//
	// - false: Data Transmission Service tasks submitted by default in this project use the Data Transmission Service shared resource group.
	//
	// example:
	//
	// true
	EnableTunnelQuotaRoute *bool `json:"enableTunnelQuotaRoute,omitempty" xml:"enableTunnelQuotaRoute,omitempty"`
	// The storage encryption properties.
	Encryption *GetProjectResponseBodyDataPropertiesEncryption `json:"encryption,omitempty" xml:"encryption,omitempty" type:"Struct"`
	// The properties of the external project.
	ExternalProjectProperties *GetProjectResponseBodyDataPropertiesExternalProjectProperties `json:"externalProjectProperties,omitempty" xml:"externalProjectProperties,omitempty" type:"Struct"`
	// The foreign table cache quota.
	//
	// example:
	//
	// fdc_quota
	FdcQuota *string `json:"fdcQuota,omitempty" xml:"fdcQuota,omitempty"`
	// The retention period of backup data in days. During this period, you can restore the current version to any backed-up data version.
	//
	// Valid values: 0 to 30. Default value: 1. A value of 0 indicates that the backup feature is disabled.
	//
	// example:
	//
	// 1
	RetentionDays *int64 `json:"retentionDays,omitempty" xml:"retentionDays,omitempty"`
	// The maximum consumption threshold for a single SQL statement.
	//
	// Unit: Scanned data volume (GB) × Complexity.
	//
	// example:
	//
	// 1500
	SqlMeteringMax *string `json:"sqlMeteringMax,omitempty" xml:"sqlMeteringMax,omitempty"`
	// <props="china">[Tiered storage](https://www.alibabacloud.com/help/en/maxcompute/user-guide/tiered-storage)
	//
	// <props="intl">[Tiered storage](https://www.alibabacloud.com/help/zh/maxcompute/user-guide/tiered-storage) information.
	StorageTierInfo *GetProjectResponseBodyDataPropertiesStorageTierInfo `json:"storageTierInfo,omitempty" xml:"storageTierInfo,omitempty" type:"Struct"`
	// The lifecycle properties of tables.
	TableLifecycle *GetProjectResponseBodyDataPropertiesTableLifecycle `json:"tableLifecycle,omitempty" xml:"tableLifecycle,omitempty" type:"Struct"`
	// <props="china">[Tiered storage lifecycle rules](https://www.alibabacloud.com/help/en/maxcompute/user-guide/tiered-storage#f61fc9db76nna)
	//
	// <props="intl">[Tiered storage lifecycle rules](https://www.alibabacloud.com/help/zh/maxcompute/user-guide/tiered-storage#f61fc9db76nna) properties. After configuration, the system automatically triggers the conversion of tiered storage types based on these rules.
	TableLifecycleConfig *GetProjectResponseBodyDataPropertiesTableLifecycleConfig `json:"tableLifecycleConfig,omitempty" xml:"tableLifecycleConfig,omitempty" type:"Struct"`
	// The time zone of the project, which corresponds to the `odps.sql.timezone` property.
	//
	// example:
	//
	// Asia/Shanghai
	Timezone *string `json:"timezone,omitempty" xml:"timezone,omitempty"`
	// The <props="china">[Data Transmission Service](https://www.alibabacloud.com/help/en/maxcompute/user-guide/overview-of-dts)
	//
	// <props="intl">[Data Transmission Service](https://www.alibabacloud.com/help/zh/maxcompute/user-guide/overview-of-dts) EPS resource group attached to the project.
	//
	// - Default (Data Transmission Service shared EPS resource group): The project is not allowed to use Data Transmission Service (subscription) EPS resource groups. Regardless of the default Data Transmission EPS resource group setting, Data Transmission EPS resource tasks committed by default in this project automatically use the Default EPS resource group.
	//
	// - Data Transmission Service (subscription) EPS resource group: The project is allowed to use Data Transmission Service (subscription) EPS resource groups.
	//
	// example:
	//
	// Default
	TunnelQuota *string `json:"tunnelQuota,omitempty" xml:"tunnelQuota,omitempty"`
	// The data type edition. Valid values:
	//
	// - **1**: Edition 1.0.
	//
	// - **2**: Edition 2.0.
	//
	// - **hive**: Hive-compatible edition.
	//
	// For more information about the differences among the three data type editions, see <props="china">[Data type editions](https://www.alibabacloud.com/help/en/maxcompute/user-guide/data-type-editions)
	//
	// <props="intl">[Data type editions](https://www.alibabacloud.com/help/zh/maxcompute/user-guide/data-type-editions).
	//
	// example:
	//
	// 2.0
	TypeSystem *string `json:"typeSystem,omitempty" xml:"typeSystem,omitempty"`
}

func (s GetProjectResponseBodyDataProperties) String() string {
	return dara.Prettify(s)
}

func (s GetProjectResponseBodyDataProperties) GoString() string {
	return s.String()
}

func (s *GetProjectResponseBodyDataProperties) GetAllowFullScan() *bool {
	return s.AllowFullScan
}

func (s *GetProjectResponseBodyDataProperties) GetAutoMvQuotaGb() *int64 {
	return s.AutoMvQuotaGb
}

func (s *GetProjectResponseBodyDataProperties) GetElderTunnelQuota() *string {
	return s.ElderTunnelQuota
}

func (s *GetProjectResponseBodyDataProperties) GetEnableAutoMv() *bool {
	return s.EnableAutoMv
}

func (s *GetProjectResponseBodyDataProperties) GetEnableDataMasking() *bool {
	return s.EnableDataMasking
}

func (s *GetProjectResponseBodyDataProperties) GetEnableDecimal2() *bool {
	return s.EnableDecimal2
}

func (s *GetProjectResponseBodyDataProperties) GetEnableDr() *bool {
	return s.EnableDr
}

func (s *GetProjectResponseBodyDataProperties) GetEnableFdcCacheForce() *bool {
	return s.EnableFdcCacheForce
}

func (s *GetProjectResponseBodyDataProperties) GetEnableTieredStorage() *bool {
	return s.EnableTieredStorage
}

func (s *GetProjectResponseBodyDataProperties) GetEnableTunnelQuotaRoute() *bool {
	return s.EnableTunnelQuotaRoute
}

func (s *GetProjectResponseBodyDataProperties) GetEncryption() *GetProjectResponseBodyDataPropertiesEncryption {
	return s.Encryption
}

func (s *GetProjectResponseBodyDataProperties) GetExternalProjectProperties() *GetProjectResponseBodyDataPropertiesExternalProjectProperties {
	return s.ExternalProjectProperties
}

func (s *GetProjectResponseBodyDataProperties) GetFdcQuota() *string {
	return s.FdcQuota
}

func (s *GetProjectResponseBodyDataProperties) GetRetentionDays() *int64 {
	return s.RetentionDays
}

func (s *GetProjectResponseBodyDataProperties) GetSqlMeteringMax() *string {
	return s.SqlMeteringMax
}

func (s *GetProjectResponseBodyDataProperties) GetStorageTierInfo() *GetProjectResponseBodyDataPropertiesStorageTierInfo {
	return s.StorageTierInfo
}

func (s *GetProjectResponseBodyDataProperties) GetTableLifecycle() *GetProjectResponseBodyDataPropertiesTableLifecycle {
	return s.TableLifecycle
}

func (s *GetProjectResponseBodyDataProperties) GetTableLifecycleConfig() *GetProjectResponseBodyDataPropertiesTableLifecycleConfig {
	return s.TableLifecycleConfig
}

func (s *GetProjectResponseBodyDataProperties) GetTimezone() *string {
	return s.Timezone
}

func (s *GetProjectResponseBodyDataProperties) GetTunnelQuota() *string {
	return s.TunnelQuota
}

func (s *GetProjectResponseBodyDataProperties) GetTypeSystem() *string {
	return s.TypeSystem
}

func (s *GetProjectResponseBodyDataProperties) SetAllowFullScan(v bool) *GetProjectResponseBodyDataProperties {
	s.AllowFullScan = &v
	return s
}

func (s *GetProjectResponseBodyDataProperties) SetAutoMvQuotaGb(v int64) *GetProjectResponseBodyDataProperties {
	s.AutoMvQuotaGb = &v
	return s
}

func (s *GetProjectResponseBodyDataProperties) SetElderTunnelQuota(v string) *GetProjectResponseBodyDataProperties {
	s.ElderTunnelQuota = &v
	return s
}

func (s *GetProjectResponseBodyDataProperties) SetEnableAutoMv(v bool) *GetProjectResponseBodyDataProperties {
	s.EnableAutoMv = &v
	return s
}

func (s *GetProjectResponseBodyDataProperties) SetEnableDataMasking(v bool) *GetProjectResponseBodyDataProperties {
	s.EnableDataMasking = &v
	return s
}

func (s *GetProjectResponseBodyDataProperties) SetEnableDecimal2(v bool) *GetProjectResponseBodyDataProperties {
	s.EnableDecimal2 = &v
	return s
}

func (s *GetProjectResponseBodyDataProperties) SetEnableDr(v bool) *GetProjectResponseBodyDataProperties {
	s.EnableDr = &v
	return s
}

func (s *GetProjectResponseBodyDataProperties) SetEnableFdcCacheForce(v bool) *GetProjectResponseBodyDataProperties {
	s.EnableFdcCacheForce = &v
	return s
}

func (s *GetProjectResponseBodyDataProperties) SetEnableTieredStorage(v bool) *GetProjectResponseBodyDataProperties {
	s.EnableTieredStorage = &v
	return s
}

func (s *GetProjectResponseBodyDataProperties) SetEnableTunnelQuotaRoute(v bool) *GetProjectResponseBodyDataProperties {
	s.EnableTunnelQuotaRoute = &v
	return s
}

func (s *GetProjectResponseBodyDataProperties) SetEncryption(v *GetProjectResponseBodyDataPropertiesEncryption) *GetProjectResponseBodyDataProperties {
	s.Encryption = v
	return s
}

func (s *GetProjectResponseBodyDataProperties) SetExternalProjectProperties(v *GetProjectResponseBodyDataPropertiesExternalProjectProperties) *GetProjectResponseBodyDataProperties {
	s.ExternalProjectProperties = v
	return s
}

func (s *GetProjectResponseBodyDataProperties) SetFdcQuota(v string) *GetProjectResponseBodyDataProperties {
	s.FdcQuota = &v
	return s
}

func (s *GetProjectResponseBodyDataProperties) SetRetentionDays(v int64) *GetProjectResponseBodyDataProperties {
	s.RetentionDays = &v
	return s
}

func (s *GetProjectResponseBodyDataProperties) SetSqlMeteringMax(v string) *GetProjectResponseBodyDataProperties {
	s.SqlMeteringMax = &v
	return s
}

func (s *GetProjectResponseBodyDataProperties) SetStorageTierInfo(v *GetProjectResponseBodyDataPropertiesStorageTierInfo) *GetProjectResponseBodyDataProperties {
	s.StorageTierInfo = v
	return s
}

func (s *GetProjectResponseBodyDataProperties) SetTableLifecycle(v *GetProjectResponseBodyDataPropertiesTableLifecycle) *GetProjectResponseBodyDataProperties {
	s.TableLifecycle = v
	return s
}

func (s *GetProjectResponseBodyDataProperties) SetTableLifecycleConfig(v *GetProjectResponseBodyDataPropertiesTableLifecycleConfig) *GetProjectResponseBodyDataProperties {
	s.TableLifecycleConfig = v
	return s
}

func (s *GetProjectResponseBodyDataProperties) SetTimezone(v string) *GetProjectResponseBodyDataProperties {
	s.Timezone = &v
	return s
}

func (s *GetProjectResponseBodyDataProperties) SetTunnelQuota(v string) *GetProjectResponseBodyDataProperties {
	s.TunnelQuota = &v
	return s
}

func (s *GetProjectResponseBodyDataProperties) SetTypeSystem(v string) *GetProjectResponseBodyDataProperties {
	s.TypeSystem = &v
	return s
}

func (s *GetProjectResponseBodyDataProperties) Validate() error {
	if s.Encryption != nil {
		if err := s.Encryption.Validate(); err != nil {
			return err
		}
	}
	if s.ExternalProjectProperties != nil {
		if err := s.ExternalProjectProperties.Validate(); err != nil {
			return err
		}
	}
	if s.StorageTierInfo != nil {
		if err := s.StorageTierInfo.Validate(); err != nil {
			return err
		}
	}
	if s.TableLifecycle != nil {
		if err := s.TableLifecycle.Validate(); err != nil {
			return err
		}
	}
	if s.TableLifecycleConfig != nil {
		if err := s.TableLifecycleConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetProjectResponseBodyDataPropertiesEncryption struct {
	// The data encryption algorithm. The encryption algorithms supported by the key include AES256, AESCTR, and RC4.
	//
	// example:
	//
	// AES256
	Algorithm *string `json:"algorithm,omitempty" xml:"algorithm,omitempty"`
	// Specifies whether data encryption is enabled for the project. For more information about data encryption, see
	//
	// <props="china">[Storage encryption](https://www.alibabacloud.com/help/en/maxcompute/security-and-compliance/storage-encryption)
	//
	// <props="intl">[Storage encryption](https://www.alibabacloud.com/help/zh/maxcompute/security-and-compliance/storage-encryption).
	//
	// example:
	//
	// true
	Enable *bool `json:"enable,omitempty" xml:"enable,omitempty"`
	// The type of the key used for data encryption. Valid values include the default key (MaxCompute Default Key) and Bring Your Own Key (BYOK). The default key is a default key created internally by MaxCompute.
	//
	// example:
	//
	// dafault
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
}

func (s GetProjectResponseBodyDataPropertiesEncryption) String() string {
	return dara.Prettify(s)
}

func (s GetProjectResponseBodyDataPropertiesEncryption) GoString() string {
	return s.String()
}

func (s *GetProjectResponseBodyDataPropertiesEncryption) GetAlgorithm() *string {
	return s.Algorithm
}

func (s *GetProjectResponseBodyDataPropertiesEncryption) GetEnable() *bool {
	return s.Enable
}

func (s *GetProjectResponseBodyDataPropertiesEncryption) GetKey() *string {
	return s.Key
}

func (s *GetProjectResponseBodyDataPropertiesEncryption) SetAlgorithm(v string) *GetProjectResponseBodyDataPropertiesEncryption {
	s.Algorithm = &v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesEncryption) SetEnable(v bool) *GetProjectResponseBodyDataPropertiesEncryption {
	s.Enable = &v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesEncryption) SetKey(v string) *GetProjectResponseBodyDataPropertiesEncryption {
	s.Key = &v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesEncryption) Validate() error {
	return dara.Validate(s)
}

type GetProjectResponseBodyDataPropertiesExternalProjectProperties struct {
	// The ID of the external data catalog.
	//
	// example:
	//
	// catalog_example
	ExternalCatalogId *string `json:"externalCatalogId,omitempty" xml:"externalCatalogId,omitempty"`
	// The name of the external server.
	//
	// example:
	//
	// foreign_server_example
	ForeignServerName *string `json:"foreignServerName,omitempty" xml:"foreignServerName,omitempty"`
	// The external server type.
	//
	// example:
	//
	// paimon_dlf
	ForeignServerType *string `json:"foreignServerType,omitempty" xml:"foreignServerType,omitempty"`
	// Specifies whether the project is a <props="china">[Data Lakehouse 2.0](https://www.alibabacloud.com/help/en/maxcompute/user-guide/lake-warehouse-integrated-2-0-use-guide)
	//
	// <props="intl">[Data Lakehouse 2.0](https://www.alibabacloud.com/help/zh/maxcompute/user-guide/lake-warehouse-integrated-2-0-use-guide) external project.
	//
	// example:
	//
	// true
	IsExternalCatalogBound *string `json:"isExternalCatalogBound,omitempty" xml:"isExternalCatalogBound,omitempty"`
	// The table format of the external project.
	//
	// example:
	//
	// paimon
	TableFormat *string `json:"tableFormat,omitempty" xml:"tableFormat,omitempty"`
	// The data catalog mapped to the external project. The catalog format depends on the external server type.
	//
	// example:
	//
	// oss://example-bucket/iceberg/warehouse/
	Warehouse *string `json:"warehouse,omitempty" xml:"warehouse,omitempty"`
}

func (s GetProjectResponseBodyDataPropertiesExternalProjectProperties) String() string {
	return dara.Prettify(s)
}

func (s GetProjectResponseBodyDataPropertiesExternalProjectProperties) GoString() string {
	return s.String()
}

func (s *GetProjectResponseBodyDataPropertiesExternalProjectProperties) GetExternalCatalogId() *string {
	return s.ExternalCatalogId
}

func (s *GetProjectResponseBodyDataPropertiesExternalProjectProperties) GetForeignServerName() *string {
	return s.ForeignServerName
}

func (s *GetProjectResponseBodyDataPropertiesExternalProjectProperties) GetForeignServerType() *string {
	return s.ForeignServerType
}

func (s *GetProjectResponseBodyDataPropertiesExternalProjectProperties) GetIsExternalCatalogBound() *string {
	return s.IsExternalCatalogBound
}

func (s *GetProjectResponseBodyDataPropertiesExternalProjectProperties) GetTableFormat() *string {
	return s.TableFormat
}

func (s *GetProjectResponseBodyDataPropertiesExternalProjectProperties) GetWarehouse() *string {
	return s.Warehouse
}

func (s *GetProjectResponseBodyDataPropertiesExternalProjectProperties) SetExternalCatalogId(v string) *GetProjectResponseBodyDataPropertiesExternalProjectProperties {
	s.ExternalCatalogId = &v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesExternalProjectProperties) SetForeignServerName(v string) *GetProjectResponseBodyDataPropertiesExternalProjectProperties {
	s.ForeignServerName = &v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesExternalProjectProperties) SetForeignServerType(v string) *GetProjectResponseBodyDataPropertiesExternalProjectProperties {
	s.ForeignServerType = &v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesExternalProjectProperties) SetIsExternalCatalogBound(v string) *GetProjectResponseBodyDataPropertiesExternalProjectProperties {
	s.IsExternalCatalogBound = &v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesExternalProjectProperties) SetTableFormat(v string) *GetProjectResponseBodyDataPropertiesExternalProjectProperties {
	s.TableFormat = &v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesExternalProjectProperties) SetWarehouse(v string) *GetProjectResponseBodyDataPropertiesExternalProjectProperties {
	s.Warehouse = &v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesExternalProjectProperties) Validate() error {
	return dara.Validate(s)
}

type GetProjectResponseBodyDataPropertiesStorageTierInfo struct {
	// The backup storage size.
	//
	// example:
	//
	// 86672917
	ProjectBackupSize *int64 `json:"projectBackupSize,omitempty" xml:"projectBackupSize,omitempty"`
	// The total storage usage.
	//
	// example:
	//
	// 56066037
	ProjectTotalSize *int64 `json:"projectTotalSize,omitempty" xml:"projectTotalSize,omitempty"`
	// <props="china">[Tiered storage](https://www.alibabacloud.com/help/en/maxcompute/user-guide/tiered-storage)
	//
	// <props="intl">[Tiered storage](https://www.alibabacloud.com/help/zh/maxcompute/user-guide/tiered-storage) information.
	StorageTierSize *GetProjectResponseBodyDataPropertiesStorageTierInfoStorageTierSize `json:"storageTierSize,omitempty" xml:"storageTierSize,omitempty" type:"Struct"`
}

func (s GetProjectResponseBodyDataPropertiesStorageTierInfo) String() string {
	return dara.Prettify(s)
}

func (s GetProjectResponseBodyDataPropertiesStorageTierInfo) GoString() string {
	return s.String()
}

func (s *GetProjectResponseBodyDataPropertiesStorageTierInfo) GetProjectBackupSize() *int64 {
	return s.ProjectBackupSize
}

func (s *GetProjectResponseBodyDataPropertiesStorageTierInfo) GetProjectTotalSize() *int64 {
	return s.ProjectTotalSize
}

func (s *GetProjectResponseBodyDataPropertiesStorageTierInfo) GetStorageTierSize() *GetProjectResponseBodyDataPropertiesStorageTierInfoStorageTierSize {
	return s.StorageTierSize
}

func (s *GetProjectResponseBodyDataPropertiesStorageTierInfo) SetProjectBackupSize(v int64) *GetProjectResponseBodyDataPropertiesStorageTierInfo {
	s.ProjectBackupSize = &v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesStorageTierInfo) SetProjectTotalSize(v int64) *GetProjectResponseBodyDataPropertiesStorageTierInfo {
	s.ProjectTotalSize = &v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesStorageTierInfo) SetStorageTierSize(v *GetProjectResponseBodyDataPropertiesStorageTierInfoStorageTierSize) *GetProjectResponseBodyDataPropertiesStorageTierInfo {
	s.StorageTierSize = v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesStorageTierInfo) Validate() error {
	if s.StorageTierSize != nil {
		if err := s.StorageTierSize.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetProjectResponseBodyDataPropertiesStorageTierInfoStorageTierSize struct {
	// The long-term storage usage.
	//
	// example:
	//
	// 21764917
	LongTermSize *int64 `json:"longTermSize,omitempty" xml:"longTermSize,omitempty"`
	// The low-frequency storage usage.
	//
	// example:
	//
	// 767693
	LowFrequencySize *int64 `json:"lowFrequencySize,omitempty" xml:"lowFrequencySize,omitempty"`
	// The standard storage usage.
	//
	// example:
	//
	// 27649172
	StandardSize *int64 `json:"standardSize,omitempty" xml:"standardSize,omitempty"`
}

func (s GetProjectResponseBodyDataPropertiesStorageTierInfoStorageTierSize) String() string {
	return dara.Prettify(s)
}

func (s GetProjectResponseBodyDataPropertiesStorageTierInfoStorageTierSize) GoString() string {
	return s.String()
}

func (s *GetProjectResponseBodyDataPropertiesStorageTierInfoStorageTierSize) GetLongTermSize() *int64 {
	return s.LongTermSize
}

func (s *GetProjectResponseBodyDataPropertiesStorageTierInfoStorageTierSize) GetLowFrequencySize() *int64 {
	return s.LowFrequencySize
}

func (s *GetProjectResponseBodyDataPropertiesStorageTierInfoStorageTierSize) GetStandardSize() *int64 {
	return s.StandardSize
}

func (s *GetProjectResponseBodyDataPropertiesStorageTierInfoStorageTierSize) SetLongTermSize(v int64) *GetProjectResponseBodyDataPropertiesStorageTierInfoStorageTierSize {
	s.LongTermSize = &v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesStorageTierInfoStorageTierSize) SetLowFrequencySize(v int64) *GetProjectResponseBodyDataPropertiesStorageTierInfoStorageTierSize {
	s.LowFrequencySize = &v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesStorageTierInfoStorageTierSize) SetStandardSize(v int64) *GetProjectResponseBodyDataPropertiesStorageTierInfoStorageTierSize {
	s.StandardSize = &v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesStorageTierInfoStorageTierSize) Validate() error {
	return dara.Validate(s)
}

type GetProjectResponseBodyDataPropertiesTableLifecycle struct {
	// The lifecycle type. Valid values:
	//
	// - **mandatory**: The LIFECYCLE clause is required. You must specify a lifecycle for the table.
	//
	// - **optional**: The LIFECYCLE clause is optional when you create a table. If you do not specify a lifecycle for the table, the table remains valid permanently.
	//
	// - **inherit**: If you do not specify a lifecycle for the table when you create it, the lifecycle of the table is the value of the odps.table.lifecycle.value property.
	//
	// example:
	//
	// optional
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The lifecycle of the table in days. Valid values: 1 to 37231. Default value: 37231.
	//
	// example:
	//
	// 37231
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s GetProjectResponseBodyDataPropertiesTableLifecycle) String() string {
	return dara.Prettify(s)
}

func (s GetProjectResponseBodyDataPropertiesTableLifecycle) GoString() string {
	return s.String()
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycle) GetType() *string {
	return s.Type
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycle) GetValue() *string {
	return s.Value
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycle) SetType(v string) *GetProjectResponseBodyDataPropertiesTableLifecycle {
	s.Type = &v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycle) SetValue(v string) *GetProjectResponseBodyDataPropertiesTableLifecycle {
	s.Value = &v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycle) Validate() error {
	return dara.Validate(s)
}

type GetProjectResponseBodyDataPropertiesTableLifecycleConfig struct {
	// The long-term storage identifier.
	TierToLongterm *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLongterm `json:"TierToLongterm,omitempty" xml:"TierToLongterm,omitempty" type:"Struct"`
	// The low-frequency storage identifier.
	TierToLowFrequency *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLowFrequency `json:"TierToLowFrequency,omitempty" xml:"TierToLowFrequency,omitempty" type:"Struct"`
}

func (s GetProjectResponseBodyDataPropertiesTableLifecycleConfig) String() string {
	return dara.Prettify(s)
}

func (s GetProjectResponseBodyDataPropertiesTableLifecycleConfig) GoString() string {
	return s.String()
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycleConfig) GetTierToLongterm() *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLongterm {
	return s.TierToLongterm
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycleConfig) GetTierToLowFrequency() *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLowFrequency {
	return s.TierToLowFrequency
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycleConfig) SetTierToLongterm(v *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLongterm) *GetProjectResponseBodyDataPropertiesTableLifecycleConfig {
	s.TierToLongterm = v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycleConfig) SetTierToLowFrequency(v *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLowFrequency) *GetProjectResponseBodyDataPropertiesTableLifecycleConfig {
	s.TierToLowFrequency = v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycleConfig) Validate() error {
	if s.TierToLongterm != nil {
		if err := s.TierToLongterm.Validate(); err != nil {
			return err
		}
	}
	if s.TierToLowFrequency != nil {
		if err := s.TierToLowFrequency.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLongterm struct {
	// The number of days after the last access time of the data. If the number of days exceeds this value, the system automatically sets the storage tier. This corresponds to the `LastAccessTime` of the table or partition.
	//
	// > If the LastAccessTime of the table or partition is empty:
	//
	// > - For tables or partitions created before October 1, 2023, the calculation is based on 00:00:00 on October 1, 2023, in the UTC+0 time zone by default.
	//
	// > - For tables or partitions created after October 1, 2023, if the data has never been accessed, the calculation is based on the CreateTime.
	//
	// example:
	//
	// 180
	DaysAfterLastAccessGreaterThan *int64 `json:"DaysAfterLastAccessGreaterThan,omitempty" xml:"DaysAfterLastAccessGreaterThan,omitempty"`
	// The number of days after the last modification time of the data. If the number of days exceeds this value, the system automatically sets the storage tier. This corresponds to the `LastModifiedTime` of the table or partition.
	//
	// example:
	//
	// 180
	DaysAfterLastModificationGreaterThan *int64 `json:"DaysAfterLastModificationGreaterThan,omitempty" xml:"DaysAfterLastModificationGreaterThan,omitempty"`
	// The number of days since the last storage tier conversion.
	//
	// example:
	//
	// 1
	DaysAfterLastTierModificationGreaterThan *int64 `json:"DaysAfterLastTierModificationGreaterThan,omitempty" xml:"DaysAfterLastTierModificationGreaterThan,omitempty"`
}

func (s GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLongterm) String() string {
	return dara.Prettify(s)
}

func (s GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLongterm) GoString() string {
	return s.String()
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLongterm) GetDaysAfterLastAccessGreaterThan() *int64 {
	return s.DaysAfterLastAccessGreaterThan
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLongterm) GetDaysAfterLastModificationGreaterThan() *int64 {
	return s.DaysAfterLastModificationGreaterThan
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLongterm) GetDaysAfterLastTierModificationGreaterThan() *int64 {
	return s.DaysAfterLastTierModificationGreaterThan
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLongterm) SetDaysAfterLastAccessGreaterThan(v int64) *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLongterm {
	s.DaysAfterLastAccessGreaterThan = &v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLongterm) SetDaysAfterLastModificationGreaterThan(v int64) *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLongterm {
	s.DaysAfterLastModificationGreaterThan = &v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLongterm) SetDaysAfterLastTierModificationGreaterThan(v int64) *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLongterm {
	s.DaysAfterLastTierModificationGreaterThan = &v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLongterm) Validate() error {
	return dara.Validate(s)
}

type GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLowFrequency struct {
	// The number of days after the last access time of the data. If the number of days exceeds this value, the system automatically sets the storage tier. This corresponds to the `LastAccessTime` of the table or partition.
	//
	// > If the LastAccessTime of the table or partition is empty:
	//
	// > - For tables or partitions created before October 1, 2023, the calculation is based on 00:00:00 on October 1, 2023, in the UTC+0 time zone by default.
	//
	// > - For tables or partitions created after October 1, 2023, if the data has never been accessed, the calculation is based on the CreateTime.
	//
	// example:
	//
	// 30
	DaysAfterLastAccessGreaterThan *int64 `json:"DaysAfterLastAccessGreaterThan,omitempty" xml:"DaysAfterLastAccessGreaterThan,omitempty"`
	// The number of days after the last modification time of the data. If the number of days exceeds this value, the system automatically sets the storage tier. This corresponds to the `LastModifiedTime` of the table or partition.
	//
	// example:
	//
	// 30
	DaysAfterLastModificationGreaterThan *int64 `json:"DaysAfterLastModificationGreaterThan,omitempty" xml:"DaysAfterLastModificationGreaterThan,omitempty"`
	// The number of days since the last storage tier conversion.
	//
	// example:
	//
	// 1
	DaysAfterLastTierModificationGreaterThan *int64 `json:"DaysAfterLastTierModificationGreaterThan,omitempty" xml:"DaysAfterLastTierModificationGreaterThan,omitempty"`
}

func (s GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLowFrequency) String() string {
	return dara.Prettify(s)
}

func (s GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLowFrequency) GoString() string {
	return s.String()
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLowFrequency) GetDaysAfterLastAccessGreaterThan() *int64 {
	return s.DaysAfterLastAccessGreaterThan
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLowFrequency) GetDaysAfterLastModificationGreaterThan() *int64 {
	return s.DaysAfterLastModificationGreaterThan
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLowFrequency) GetDaysAfterLastTierModificationGreaterThan() *int64 {
	return s.DaysAfterLastTierModificationGreaterThan
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLowFrequency) SetDaysAfterLastAccessGreaterThan(v int64) *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLowFrequency {
	s.DaysAfterLastAccessGreaterThan = &v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLowFrequency) SetDaysAfterLastModificationGreaterThan(v int64) *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLowFrequency {
	s.DaysAfterLastModificationGreaterThan = &v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLowFrequency) SetDaysAfterLastTierModificationGreaterThan(v int64) *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLowFrequency {
	s.DaysAfterLastTierModificationGreaterThan = &v
	return s
}

func (s *GetProjectResponseBodyDataPropertiesTableLifecycleConfigTierToLowFrequency) Validate() error {
	return dara.Validate(s)
}

type GetProjectResponseBodyDataSaleTag struct {
	// The instance ID of the default compute quota.
	//
	// example:
	//
	// b7afb7d1-****-****-****-c393669c307b
	ResourceId *string `json:"resourceId,omitempty" xml:"resourceId,omitempty"`
	// The billing method of the default compute quota.
	//
	// example:
	//
	// PayAsYouGo
	ResourceType *string `json:"resourceType,omitempty" xml:"resourceType,omitempty"`
}

func (s GetProjectResponseBodyDataSaleTag) String() string {
	return dara.Prettify(s)
}

func (s GetProjectResponseBodyDataSaleTag) GoString() string {
	return s.String()
}

func (s *GetProjectResponseBodyDataSaleTag) GetResourceId() *string {
	return s.ResourceId
}

func (s *GetProjectResponseBodyDataSaleTag) GetResourceType() *string {
	return s.ResourceType
}

func (s *GetProjectResponseBodyDataSaleTag) SetResourceId(v string) *GetProjectResponseBodyDataSaleTag {
	s.ResourceId = &v
	return s
}

func (s *GetProjectResponseBodyDataSaleTag) SetResourceType(v string) *GetProjectResponseBodyDataSaleTag {
	s.ResourceType = &v
	return s
}

func (s *GetProjectResponseBodyDataSaleTag) Validate() error {
	return dara.Validate(s)
}

type GetProjectResponseBodyDataSecurityProperties struct {
	// Specifies whether <props="china">[download control](https://www.alibabacloud.com/help/en/maxcompute/user-guide/download-control)
	//
	// <props="intl">[download control](https://www.alibabacloud.com/help/zh/maxcompute/user-guide/label-based-access-control) is used. By default, this feature is disabled.
	//
	// example:
	//
	// false
	EnableDownloadPrivilege *bool `json:"enableDownloadPrivilege,omitempty" xml:"enableDownloadPrivilege,omitempty"`
	// Specifies whether IAM permissions are enabled. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// example:
	//
	// false
	EnableNamespacePrivilege *bool `json:"enableNamespacePrivilege,omitempty" xml:"enableNamespacePrivilege,omitempty"`
	// Specifies whether <props="china">[label-based access control](https://www.alibabacloud.com/help/en/maxcompute/user-guide/label-based-access-control)
	//
	// <props="intl">[label-based access control](https://www.alibabacloud.com/help/zh/maxcompute/user-guide/label-based-access-control) is used. By default, this feature is disabled.
	//
	// example:
	//
	// false
	LabelSecurity *bool `json:"labelSecurity,omitempty" xml:"labelSecurity,omitempty"`
	// Specifies whether object creators are granted access permissions on the objects they create. By default, this feature is enabled.
	//
	// example:
	//
	// true
	ObjectCreatorHasAccessPermission *bool `json:"objectCreatorHasAccessPermission,omitempty" xml:"objectCreatorHasAccessPermission,omitempty"`
	// Specifies whether object creators are granted the permission to authorize access to the objects they create. By default, this feature is enabled.
	//
	// example:
	//
	// true
	ObjectCreatorHasGrantPermission *bool `json:"objectCreatorHasGrantPermission,omitempty" xml:"objectCreatorHasGrantPermission,omitempty"`
	// <props="china">[Data protection mechanism](https://www.alibabacloud.com/help/en/maxcompute/security-and-compliance/project-data-protection)
	//
	// <props="intl">[Data protection mechanism](https://www.alibabacloud.com/help/zh/maxcompute/security-and-compliance/project-data-protection) properties.
	ProjectProtection *GetProjectResponseBodyDataSecurityPropertiesProjectProtection `json:"projectProtection,omitempty" xml:"projectProtection,omitempty" type:"Struct"`
	// Specifies whether <props="china">[ACL-based access control](https://www.alibabacloud.com/help/en/maxcompute/user-guide/acl-based-access-control)
	//
	// <props="intl">[ACL-based access control](https://www.alibabacloud.com/help/zh/maxcompute/user-guide/acl-based-access-control) is used. By default, this feature is enabled.
	//
	// example:
	//
	// true
	UsingAcl *bool `json:"usingAcl,omitempty" xml:"usingAcl,omitempty"`
	// Specifies whether <props="china">[policy-based access control](https://www.alibabacloud.com/help/en/maxcompute/user-guide/policy-based-access-control-1)
	//
	// <props="intl">[policy-based access control](https://www.alibabacloud.com/help/zh/maxcompute/user-guide/policy-based-access-control-1) is used. By default, this feature is enabled.
	//
	// example:
	//
	// true
	UsingPolicy *bool `json:"usingPolicy,omitempty" xml:"usingPolicy,omitempty"`
}

func (s GetProjectResponseBodyDataSecurityProperties) String() string {
	return dara.Prettify(s)
}

func (s GetProjectResponseBodyDataSecurityProperties) GoString() string {
	return s.String()
}

func (s *GetProjectResponseBodyDataSecurityProperties) GetEnableDownloadPrivilege() *bool {
	return s.EnableDownloadPrivilege
}

func (s *GetProjectResponseBodyDataSecurityProperties) GetEnableNamespacePrivilege() *bool {
	return s.EnableNamespacePrivilege
}

func (s *GetProjectResponseBodyDataSecurityProperties) GetLabelSecurity() *bool {
	return s.LabelSecurity
}

func (s *GetProjectResponseBodyDataSecurityProperties) GetObjectCreatorHasAccessPermission() *bool {
	return s.ObjectCreatorHasAccessPermission
}

func (s *GetProjectResponseBodyDataSecurityProperties) GetObjectCreatorHasGrantPermission() *bool {
	return s.ObjectCreatorHasGrantPermission
}

func (s *GetProjectResponseBodyDataSecurityProperties) GetProjectProtection() *GetProjectResponseBodyDataSecurityPropertiesProjectProtection {
	return s.ProjectProtection
}

func (s *GetProjectResponseBodyDataSecurityProperties) GetUsingAcl() *bool {
	return s.UsingAcl
}

func (s *GetProjectResponseBodyDataSecurityProperties) GetUsingPolicy() *bool {
	return s.UsingPolicy
}

func (s *GetProjectResponseBodyDataSecurityProperties) SetEnableDownloadPrivilege(v bool) *GetProjectResponseBodyDataSecurityProperties {
	s.EnableDownloadPrivilege = &v
	return s
}

func (s *GetProjectResponseBodyDataSecurityProperties) SetEnableNamespacePrivilege(v bool) *GetProjectResponseBodyDataSecurityProperties {
	s.EnableNamespacePrivilege = &v
	return s
}

func (s *GetProjectResponseBodyDataSecurityProperties) SetLabelSecurity(v bool) *GetProjectResponseBodyDataSecurityProperties {
	s.LabelSecurity = &v
	return s
}

func (s *GetProjectResponseBodyDataSecurityProperties) SetObjectCreatorHasAccessPermission(v bool) *GetProjectResponseBodyDataSecurityProperties {
	s.ObjectCreatorHasAccessPermission = &v
	return s
}

func (s *GetProjectResponseBodyDataSecurityProperties) SetObjectCreatorHasGrantPermission(v bool) *GetProjectResponseBodyDataSecurityProperties {
	s.ObjectCreatorHasGrantPermission = &v
	return s
}

func (s *GetProjectResponseBodyDataSecurityProperties) SetProjectProtection(v *GetProjectResponseBodyDataSecurityPropertiesProjectProtection) *GetProjectResponseBodyDataSecurityProperties {
	s.ProjectProtection = v
	return s
}

func (s *GetProjectResponseBodyDataSecurityProperties) SetUsingAcl(v bool) *GetProjectResponseBodyDataSecurityProperties {
	s.UsingAcl = &v
	return s
}

func (s *GetProjectResponseBodyDataSecurityProperties) SetUsingPolicy(v bool) *GetProjectResponseBodyDataSecurityProperties {
	s.UsingPolicy = &v
	return s
}

func (s *GetProjectResponseBodyDataSecurityProperties) Validate() error {
	if s.ProjectProtection != nil {
		if err := s.ProjectProtection.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetProjectResponseBodyDataSecurityPropertiesProjectProtection struct {
	// If project data protection is enabled, you can configure exceptions or trusted projects to allow specified users to transfer data of specified objects to specified projects. All scenarios described in the exception policy can bypass the data protection mechanism.
	//
	// example:
	//
	// {
	//
	//       "Version": "1",
	//
	//       "Statement": [
	//
	//             {
	//
	//                   "Effect": "Allow",
	//
	//                   "Principal": "",
	//
	//                   "Action": [
	//
	//                         "odps:[, , ...]"
	//
	//                   ],
	//
	//                   "Resource": "acs:odps:*:",
	//
	//                   "Condition": {
	//
	//                         "StringEquals": {
	//
	//                               "odps:TaskType": [
	//
	//                                     ""
	//
	//                               ]
	//
	//                         }
	//
	//                   }
	//
	//             }
	//
	//       ]
	//
	// }
	ExceptionPolicy *string `json:"exceptionPolicy,omitempty" xml:"exceptionPolicy,omitempty"`
	// Specifies whether the <props="china">[data protection mechanism](https://www.alibabacloud.com/help/en/maxcompute/security-and-compliance/project-data-protection)
	//
	// <props="intl">[data protection mechanism](https://www.alibabacloud.com/help/zh/maxcompute/security-and-compliance/project-data-protection) is enabled for the project to prohibit or allow data streams out of the project. The default enabling status is disabled.
	//
	// example:
	//
	// true
	Protected *bool `json:"protected,omitempty" xml:"protected,omitempty"`
}

func (s GetProjectResponseBodyDataSecurityPropertiesProjectProtection) String() string {
	return dara.Prettify(s)
}

func (s GetProjectResponseBodyDataSecurityPropertiesProjectProtection) GoString() string {
	return s.String()
}

func (s *GetProjectResponseBodyDataSecurityPropertiesProjectProtection) GetExceptionPolicy() *string {
	return s.ExceptionPolicy
}

func (s *GetProjectResponseBodyDataSecurityPropertiesProjectProtection) GetProtected() *bool {
	return s.Protected
}

func (s *GetProjectResponseBodyDataSecurityPropertiesProjectProtection) SetExceptionPolicy(v string) *GetProjectResponseBodyDataSecurityPropertiesProjectProtection {
	s.ExceptionPolicy = &v
	return s
}

func (s *GetProjectResponseBodyDataSecurityPropertiesProjectProtection) SetProtected(v bool) *GetProjectResponseBodyDataSecurityPropertiesProjectProtection {
	s.Protected = &v
	return s
}

func (s *GetProjectResponseBodyDataSecurityPropertiesProjectProtection) Validate() error {
	return dara.Validate(s)
}

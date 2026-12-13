// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDBInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoRenew(v bool) *CreateDBInstanceRequest
	GetAutoRenew() *bool
	SetCNNodeCount(v int32) *CreateDBInstanceRequest
	GetCNNodeCount() *int32
	SetClientToken(v string) *CreateDBInstanceRequest
	GetClientToken() *string
	SetCnClass(v string) *CreateDBInstanceRequest
	GetCnClass() *string
	SetCpuType(v string) *CreateDBInstanceRequest
	GetCpuType() *string
	SetDBNodeClass(v string) *CreateDBInstanceRequest
	GetDBNodeClass() *string
	SetDBNodeCount(v int32) *CreateDBInstanceRequest
	GetDBNodeCount() *int32
	SetDNNodeCount(v int32) *CreateDBInstanceRequest
	GetDNNodeCount() *int32
	SetDescription(v string) *CreateDBInstanceRequest
	GetDescription() *string
	SetDnClass(v string) *CreateDBInstanceRequest
	GetDnClass() *string
	SetDnStorageSpace(v string) *CreateDBInstanceRequest
	GetDnStorageSpace() *string
	SetEngineVersion(v string) *CreateDBInstanceRequest
	GetEngineVersion() *string
	SetExtraParams(v map[string]*string) *CreateDBInstanceRequest
	GetExtraParams() map[string]*string
	SetIsColumnarReadDBInstance(v bool) *CreateDBInstanceRequest
	GetIsColumnarReadDBInstance() *bool
	SetIsReadDBInstance(v bool) *CreateDBInstanceRequest
	GetIsReadDBInstance() *bool
	SetNetworkType(v string) *CreateDBInstanceRequest
	GetNetworkType() *string
	SetOriginMinorVersion(v string) *CreateDBInstanceRequest
	GetOriginMinorVersion() *string
	SetPayType(v string) *CreateDBInstanceRequest
	GetPayType() *string
	SetPeriod(v string) *CreateDBInstanceRequest
	GetPeriod() *string
	SetPrimaryDBInstanceName(v string) *CreateDBInstanceRequest
	GetPrimaryDBInstanceName() *string
	SetPrimaryZone(v string) *CreateDBInstanceRequest
	GetPrimaryZone() *string
	SetRegionId(v string) *CreateDBInstanceRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *CreateDBInstanceRequest
	GetResourceGroupId() *string
	SetSecondaryZone(v string) *CreateDBInstanceRequest
	GetSecondaryZone() *string
	SetSeries(v string) *CreateDBInstanceRequest
	GetSeries() *string
	SetServerlessConfiguration(v *CreateDBInstanceRequestServerlessConfiguration) *CreateDBInstanceRequest
	GetServerlessConfiguration() *CreateDBInstanceRequestServerlessConfiguration
	SetSpecCategory(v string) *CreateDBInstanceRequest
	GetSpecCategory() *string
	SetSpecificationComplete(v bool) *CreateDBInstanceRequest
	GetSpecificationComplete() *bool
	SetStorageType(v string) *CreateDBInstanceRequest
	GetStorageType() *string
	SetTertiaryZone(v string) *CreateDBInstanceRequest
	GetTertiaryZone() *string
	SetTopologyType(v string) *CreateDBInstanceRequest
	GetTopologyType() *string
	SetUsedTime(v int32) *CreateDBInstanceRequest
	GetUsedTime() *int32
	SetVPCId(v string) *CreateDBInstanceRequest
	GetVPCId() *string
	SetVSwitchId(v string) *CreateDBInstanceRequest
	GetVSwitchId() *string
	SetZoneId(v string) *CreateDBInstanceRequest
	GetZoneId() *string
}

type CreateDBInstanceRequest struct {
	// Specifies whether to enable auto-renewal. Default value: true. Valid values:
	//
	// - **true**: Enables auto-renewal.
	//
	// - **false**: Disables auto-renewal.
	//
	// example:
	//
	// true
	AutoRenew *bool `json:"AutoRenew,omitempty" xml:"AutoRenew,omitempty"`
	// The number of compute nodes.
	//
	// example:
	//
	// 2
	CNNodeCount *int32 `json:"CNNodeCount,omitempty" xml:"CNNodeCount,omitempty"`
	// The client token that is used to ensure the idempotence of the request. You can specify a unique value for each request.
	//
	// example:
	//
	// xxxxxx-xxx
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The compute node class. This parameter is required when you create an Enterprise Edition instance and is not required for a Standard Edition instance.
	//
	// Enterprise Edition local node specifications:
	//
	// - **polarx.x4.medium.2e**: 2 vCPUs, 8 GB (general-purpose)
	//
	// - **polarx.x4.large.2e**: 4 vCPUs, 16 GB (general-purpose)
	//
	// - **polarx.x4.xlarge.2e**: 8 vCPUs, 32 GB (general-purpose)
	//
	// - **polarx.x4.2xlarge.2e**: 16 vCPUs, 64 GB (general-purpose)
	//
	// - **polarx.x8.large.2e**: 4 vCPUs, 32 GB (dedicated)
	//
	// - **polarx.x2.large.2x**: 8 vCPUs, 16 GB (dedicated)
	//
	// - **polarx.x4.xlarge.2x**: 8 vCPUs, 32 GB (dedicated)
	//
	// - **polarx.x8.xlarge.2e**: 8 vCPUs, 64 GB (dedicated)
	//
	// - **polarx.x8.2xlarge.2e**: 16 vCPUs, 128 GB (dedicated)
	//
	// - **polarx.x4.4xlarge.2e**: 32 vCPUs, 128 GB (dedicated)
	//
	// - **polarx.x8.4xlarge.2e**: 32 vCPUs, 256 GB (dedicated)
	//
	// - **polarx.st.8xlarge.2e**: 60 vCPUs, 470 GB (dedicated)
	//
	// - **polarx.st.12xlarge.2e**: 90 vCPUs, 720 GB (dedicated)
	//
	//
	// Enterprise Edition cloud node specifications:
	//
	// - **polarx.x4.medium.c2e**: 2 vCPUs, 8 GB (general-purpose)
	//
	// - **polarx.x4.large.c2e**: 4 vCPUs, 16 GB (general-purpose)
	//
	// - **polarx.x4.xlarge.c2e**: 8 vCPUs, 32 GB (general-purpose)
	//
	// - **polarx.x4.2xlarge.c2e**: 16 vCPUs, 64 GB (general-purpose)
	//
	// - **polarx.x8.large.c2e**: 4 vCPUs, 32 GB (dedicated)
	//
	// - **polarx.x2.large.c2x**: 8 vCPUs, 16 GB (dedicated)
	//
	// - **polarx.x4.xlarge.c2x**: 8 vCPUs, 32 GB (dedicated)
	//
	// - **polarx.x8.xlarge.c2e**: 8 vCPUs, 64 GB (dedicated)
	//
	// - **polarx.x8.2xlarge.c2e**: 16 vCPUs, 128 GB (dedicated)
	//
	// - **polarx.x4.4xlarge.c2e**: 32 vCPUs, 128 GB (dedicated)
	//
	// - **polarx.x8.4xlarge.c2e**: 32 vCPUs, 256 GB (dedicated)
	//
	// - **polarx.st.8xlarge.c2e**: 60 vCPUs, 470 GB (dedicated)
	//
	// - **polarx.st.12xlarge.c2e**: 90 vCPUs, 720 GB (dedicated)
	//
	// example:
	//
	// polarx.x4.medium.2e
	CnClass *string `json:"CnClass,omitempty" xml:"CnClass,omitempty"`
	// The CPU architecture type.
	//
	// example:
	//
	// x86
	CpuType *string `json:"CpuType,omitempty" xml:"CpuType,omitempty"`
	// The node class for the Standard Edition. This parameter is required when you create a Standard Edition instance and is not required for an Enterprise Edition instance.
	//
	// Standard Edition local disk specifications:
	//
	// - **mysql.n8.small.25**: 1 vCPU, 8 GB (general-purpose)
	//
	// - **mysql.n2.medium.25**: 2 vCPUs, 4 GB (general-purpose)
	//
	// - **mysql.n4.medium.25**: 2 vCPUs, 8 GB (general-purpose)
	//
	// - **mysql.n8.medium.25**: 2 vCPUs, 16 GB (general-purpose)
	//
	// - **mysql.n2.large.25**: 4 vCPUs, 8 GB (general-purpose)
	//
	// - **mysql.n4.large.25**: 4 vCPUs, 16 GB (general-purpose)
	//
	// - **mysql.n8.large.25**: 4 vCPUs, 32 GB (general-purpose)
	//
	// - **mysql.n2.xlarge.25**: 8 vCPUs, 16 GB (general-purpose)
	//
	// - **mysql.n4.xlarge.25**: 8 vCPUs, 32 GB (general-purpose)
	//
	// - **mysql.n8.xlarge.25**: 8 vCPUs, 64 GB (general-purpose)
	//
	// - **mysql.n2.2xlarge.25**: 16 vCPUs, 32 GB (general-purpose)
	//
	// - **mysql.n4.2xlarge.25**: 16 vCPUs, 64 GB (general-purpose)
	//
	// - **mysql.n8.2xlarge.25**: 16 vCPUs, 128 GB (general-purpose)
	//
	// - **mysql.x2.medium.25**: 2 vCPUs, 4 GB (dedicated)
	//
	// - **mysql.x4.medium.25**: 2 vCPUs, 8 GB (dedicated)
	//
	// - **mysql.x8.medium.25**: 2 vCPUs, 16 GB (dedicated)
	//
	// - **mysql.x2.large.25**: 4 vCPUs, 8 GB (dedicated)
	//
	// - **mysql.x4.large.25**: 4 vCPUs, 16 GB (dedicated)
	//
	// - **mysql.x8.large.25**: 4 vCPUs, 32 GB (dedicated)
	//
	// - **mysql.x2.xlarge.25**: 8 vCPUs, 16 GB (dedicated)
	//
	// - **mysql.x4.xlarge.25**: 8 vCPUs, 32 GB (dedicated)
	//
	// - **mysql.x8.xlarge.25**: 8 vCPUs, 64 GB (dedicated)
	//
	// - **mysql.x2.2xlarge.25**: 16 vCPUs, 32 GB (dedicated)
	//
	// - **mysql.x4.2xlarge.25**: 16 vCPUs, 64 GB (dedicated)
	//
	// - **mysql.x8.2xlarge.25**: 16 vCPUs, 128 GB (dedicated)
	//
	// - **mysql.x4.4xlarge.25**: 32 vCPUs, 128 GB (dedicated)
	//
	// - **mysql.x8.4xlarge.25**: 32 vCPUs, 256 GB (dedicated)
	//
	// - **mysql.x4.8xlarge.25**: 64 vCPUs, 256 GB (dedicated)
	//
	// - **mysql.x8.8xlarge.25**: 64 vCPUs, 512 GB (dedicated)
	//
	// - **mysql.st.12xlarge.25**: 90 vCPUs, 720 GB (dedicated)
	//
	// Standard Edition cloud disk specifications:
	//
	// - **polarx.mysql.n2.medium.c25**: 2 vCPUs, 4 GB (general-purpose)
	//
	// - **polarx.mysql.n4.medium.c25**: 2 vCPUs, 8 GB (general-purpose)
	//
	// - **polarx.mysql.n8.medium.c25**: 2 vCPUs, 16 GB (general-purpose)
	//
	// - **polarx.mysql.n2.large.c25**: 4 vCPUs, 8 GB (general-purpose)
	//
	// - **polarx.mysql.n4.large.c25**: 4 vCPUs, 16 GB (general-purpose)
	//
	// - **polarx.mysql.n8.large.c25**: 4 vCPUs, 32 GB (general-purpose)
	//
	// - **polarx.mysql.n2.xlarge.c25**: 8 vCPUs, 16 GB (general-purpose)
	//
	// - **polarx.mysql.n4.xlarge.c25**: 8 vCPUs, 32 GB (general-purpose)
	//
	// - **polarx.mysql.n8.xlarge.c25**: 8 vCPUs, 64 GB (general-purpose)
	//
	// - **polarx.mysql.x2.medium.c25**: 2 vCPUs, 4 GB (dedicated)
	//
	// - **polarx.mysql.x4.medium.c25**: 2 vCPUs, 8 GB (dedicated)
	//
	// - **polarx.mysql.x8.medium.c25**: 2 vCPUs, 16 GB (dedicated)
	//
	// - **polarx.mysql.x2.large.c25**: 4 vCPUs, 8 GB (dedicated)
	//
	// - **polarx.mysql.x4.large.c25**: 4 vCPUs, 16 GB (dedicated)
	//
	// - **polarx.mysql.x8.large.c25**: 4 vCPUs, 32 GB (dedicated)
	//
	// - **polarx.mysql.x2.xlarge.c25**: 8 vCPUs, 16 GB (dedicated)
	//
	// - **polarx.mysql.x4.xlarge.c25**: 8 vCPUs, 32 GB (dedicated)
	//
	// - **polarx.mysql.x8.xlarge.c25**: 8 vCPUs, 64 GB (dedicated)
	//
	// - **polarx.mysql.x2.2xlarge.c25**: 16 vCPUs, 32 GB (dedicated)
	//
	// - **polarx.mysql.x4.2xlarge.c25**: 16 vCPUs, 64 GB (dedicated)
	//
	// - **polarx.mysql.x8.2xlarge.c25**: 16 vCPUs, 128 GB (dedicated)
	//
	// - **polarx.mysql.x2.4xlarge.c25**: 32 vCPUs, 64 GB (dedicated)
	//
	// - **polarx.mysql.x4.4xlarge.c25**: 32 vCPUs, 128 GB (dedicated)
	//
	// - **polarx.mysql.x8.4xlarge.c25**: 32 vCPUs, 256 GB (dedicated)
	//
	// - **polarx.mysql.x2.8xlarge.c25**: 64 vCPUs, 128 GB (dedicated)
	//
	// - **polarx.mysql.x4.8xlarge.c25**: 64 vCPUs, 256 GB (dedicated)
	//
	// - **polarx.mysql.x8.8xlarge.c25**: 64 vCPUs, 512 GB (dedicated)
	//
	// example:
	//
	// polarx.x4.2xlarge.2d
	DBNodeClass *string `json:"DBNodeClass,omitempty" xml:"DBNodeClass,omitempty"`
	// The number of nodes in the instance. Valid values:
	//
	// - Standard Edition: 1.
	//
	// - Enterprise Edition: A value greater than or equal to 2.
	//
	// example:
	//
	// 3
	DBNodeCount *int32 `json:"DBNodeCount,omitempty" xml:"DBNodeCount,omitempty"`
	// The number of storage nodes.
	//
	// example:
	//
	// 2
	DNNodeCount *int32 `json:"DNNodeCount,omitempty" xml:"DNNodeCount,omitempty"`
	// The description of the database.
	//
	// example:
	//
	// ods_api_apidata_mobilegame_pay_api_di
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The storage node class. This parameter is required when you create an Enterprise Edition instance and is not required for a Standard Edition instance.
	//
	// Enterprise Edition local node specifications:
	//
	// - **mysql.n2.medium.25**: 2 vCPUs, 4 GB (general-purpose)
	//
	// - **mysql.n4.medium.25**: 2 vCPUs, 8 GB (general-purpose)
	//
	// - **mysql.n2.large.25**: 4 vCPUs, 8 GB (general-purpose)
	//
	// - **mysql.n4.large.25**: 4 vCPUs, 16 GB (general-purpose)
	//
	// - **mysql.n4.xlarge.25**: 8 vCPUs, 32 GB (general-purpose)
	//
	// - **mysql.n4.2xlarge.25**: 16 vCPUs, 64 GB (general-purpose)
	//
	// - **mysql.x4.large.25**: 4 vCPUs, 16 GB (dedicated)
	//
	// - **mysql.x8.large.25**: 4 vCPUs, 32 GB (dedicated)
	//
	// - **mysql.x2.xlarge.25**: 8 vCPUs, 16 GB (dedicated)
	//
	// - **mysql.x8.xlarge.25**: 8 vCPUs, 64 GB (dedicated)
	//
	// - **mysql.x8.2xlarge.25**: 16 vCPUs, 128 GB (dedicated)
	//
	// - **mysql.x4.4xlarge.25**: 32 vCPUs, 128 GB (dedicated)
	//
	// - **mysql.x8.4xlarge.25**: 32 vCPUs, 256 GB (dedicated)
	//
	// - **mysql.st.8xlarge.25**: 60 vCPUs, 470 GB (dedicated)
	//
	// - **mysql.st.12xlarge.25**: 90 vCPUs, 720 GB (dedicated)
	//
	// - **mysql.x8.45xlarge.25**: 180 vCPUs, 1440 GB (dedicated)
	//
	// - **mysql.x8.60xlarge.25**: 240 vCPUs, 1920 GB (dedicated)
	//
	//
	// Enterprise Edition cloud node specifications:
	//
	// - **polarx.mysql.n2.medium.c25**: 2 vCPUs, 4 GB (general-purpose)
	//
	// - **polarx.mysql.n4.medium.c25**: 2 vCPUs, 8 GB (general-purpose)
	//
	// - **polarx.mysql.n2.large.c25**: 4 vCPUs, 8 GB (general-purpose)
	//
	// - **polarx.mysql.n4.large.c25**: 4 vCPUs, 16 GB (general-purpose)
	//
	// - **polarx.mysql.n4.xlarge.c25**: 8 vCPUs, 32 GB (general-purpose)
	//
	// - **polarx.mysql.n4.2xlarge.c25**: 16 vCPUs, 64 GB (general-purpose)
	//
	// - **polarx.mysql.x4.large.c25**: 4 vCPUs, 16 GB (dedicated)
	//
	// - **polarx.mysql.x8.large.c25**: 4 vCPUs, 32 GB (dedicated)
	//
	// - **polarx.mysql.x2.xlarge.c25**: 8 vCPUs, 16 GB (dedicated)
	//
	// - **polarx.mysql.x8.xlarge.c25**: 8 vCPUs, 64 GB (dedicated)
	//
	// - **polarx.mysql.x8.2xlarge.c25**: 16 vCPUs, 128 GB (dedicated)
	//
	// - **polarx.mysql.x4.4xlarge.c25**: 32 vCPUs, 128 GB (dedicated)
	//
	// - **polarx.mysql.x8.4xlarge.c25**: 32 vCPUs, 256 GB (dedicated)
	//
	// - **polarx.mysql.st.8xlarge.c25**: 60 vCPUs, 470 GB (dedicated)
	//
	// - **polarx.mysql.st.12xlarge.c25**: 90 vCPUs, 720 GB (dedicated)
	//
	// - **polarx.mysql.x8.45xlarge.c25**: 180 vCPUs, 1440 GB (dedicated)
	//
	// - **polarx.mysql.x8.60xlarge.c25**: 240 vCPUs, 1920 GB (dedicated)
	//
	// example:
	//
	// mysql.n4.medium.25
	DnClass *string `json:"DnClass,omitempty" xml:"DnClass,omitempty"`
	// The disk space size of the storage node.
	//
	// example:
	//
	// 1500
	DnStorageSpace *string `json:"DnStorageSpace,omitempty" xml:"DnStorageSpace,omitempty"`
	// The MySQL DPI engine version. Valid values: 5.7 and 8.0.
	//
	// This parameter is required.
	//
	// example:
	//
	// 5.7
	EngineVersion *string `json:"EngineVersion,omitempty" xml:"EngineVersion,omitempty"`
	// The extra parameters.
	//
	// example:
	//
	// {}
	ExtraParams map[string]*string `json:"ExtraParams,omitempty" xml:"ExtraParams,omitempty"`
	// Specifies whether the created instance is a column store read-only instance.
	//
	// example:
	//
	// true
	IsColumnarReadDBInstance *bool `json:"IsColumnarReadDBInstance,omitempty" xml:"IsColumnarReadDBInstance,omitempty"`
	// Specifies whether the instance is a read-only instance. Valid values:
	//
	// - **true**: The instance is a read-only instance.
	//
	// - **false**: The instance is not a read-only instance.
	//
	// example:
	//
	// false
	IsReadDBInstance *bool `json:"IsReadDBInstance,omitempty" xml:"IsReadDBInstance,omitempty"`
	// The network type. Only VPC is supported.
	//
	// example:
	//
	// vpc
	NetworkType *string `json:"NetworkType,omitempty" xml:"NetworkType,omitempty"`
	// The minor version number. This parameter is generally not required.
	//
	// example:
	//
	// polardb-2.4.0_standard_xcluster8.4.20-20260331
	OriginMinorVersion *string `json:"OriginMinorVersion,omitempty" xml:"OriginMinorVersion,omitempty"`
	// The billing method of the instance. Valid values:
	//
	// - **PREPAY**: Subscription.
	//
	// - **POSTPAY**: Pay-as-you-go.
	//
	// This parameter is required.
	//
	// example:
	//
	// PREPAY
	PayType *string `json:"PayType,omitempty" xml:"PayType,omitempty"`
	// The billing cycle. For subscription instances, valid values are Year and Month. For pay-as-you-go instances, the default value is Hour.
	//
	// example:
	//
	// Month
	Period *string `json:"Period,omitempty" xml:"Period,omitempty"`
	// The name of the primary instance. This parameter is required if the instance is a read-only instance.
	//
	// example:
	//
	// pxc-*********
	PrimaryDBInstanceName *string `json:"PrimaryDBInstanceName,omitempty" xml:"PrimaryDBInstanceName,omitempty"`
	// The primary zone.
	//
	// example:
	//
	// cn-shenzhen-e
	PrimaryZone *string `json:"PrimaryZone,omitempty" xml:"PrimaryZone,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The resource group ID. This parameter can be left empty and is currently not supported.
	//
	// example:
	//
	// null
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The secondary zone.
	//
	// example:
	//
	// cn-shenzhen-a
	SecondaryZone *string `json:"SecondaryZone,omitempty" xml:"SecondaryZone,omitempty"`
	// The edition of the instance. Valid values:
	//
	// - enterprise: Enterprise Edition.
	//
	// - standard: Standard Edition.
	//
	// example:
	//
	// enterprise
	Series *string `json:"Series,omitempty" xml:"Series,omitempty"`
	// The Serverless configuration. This parameter is required when PayType is set to Serverless. Only the Standard Edition with agile DN Serverless is supported. The CN PCU field is not supported. The classCode uses 1 PCU as the resource unit. DnBaselinePcu is configured independently, and the initial resources are calculated by multiplying the unit resources by DnBaselinePcu. The valid range for users is 0.5 to 32 PCUs. The scale-to-zero feature is not available.
	//
	// example:
	//
	// {"ServerlessMode":"SENSITIVE","DnBaselinePcu":2,"DnMaxPcu":4,"RuleTemplateVersion":"standard-sensitive-v1","Rules":[{"category":"enlarge","rule_num":1,"window":3,"silence_period":10,"metric_expressions":[{"metric":"cpu_usage","operator":">","threshold":80}]}]}
	ServerlessConfiguration *CreateDBInstanceRequestServerlessConfiguration `json:"ServerlessConfiguration,omitempty" xml:"ServerlessConfiguration,omitempty" type:"Struct"`
	// The specification category. Valid values: general, exclusive, col_general, and col_exclusive. This parameter is required when SpecificationComplete is set to true.
	//
	// example:
	//
	// general
	SpecCategory *string `json:"SpecCategory,omitempty" xml:"SpecCategory,omitempty"`
	// Specifies whether to enable the complete specification selection mode. If this parameter is set to true, the backend uses the SpecCategory and all specification parameters provided by the caller, and no longer performs server-side specification inference.
	SpecificationComplete *bool `json:"SpecificationComplete,omitempty" xml:"SpecificationComplete,omitempty"`
	// The storage type. Valid values:
	//
	// - custom_local_ssd: Local disk.
	//
	// - cloud_auto: Cloud disk.
	//
	// example:
	//
	// cloud_auto
	StorageType *string `json:"StorageType,omitempty" xml:"StorageType,omitempty"`
	// The tertiary active zone in a Three-zone deployment.
	//
	// example:
	//
	// cn-shenzhen-e
	TertiaryZone *string `json:"TertiaryZone,omitempty" xml:"TertiaryZone,omitempty"`
	// The topology type. Valid values:
	//
	// - **3azones**: Three-zone deployment (three active zones).
	//
	// - **1azone**: Single-zone deployment (one active zone).
	//
	// This parameter is required.
	//
	// example:
	//
	// 3azones
	TopologyType *string `json:"TopologyType,omitempty" xml:"TopologyType,omitempty"`
	// The subscription duration when the billing method is subscription. You can specify a duration in months or years.
	//
	// > If Period is set to Year, valid values are 1, 2, and 3.
	//
	// example:
	//
	// 1
	UsedTime *int32 `json:"UsedTime,omitempty" xml:"UsedTime,omitempty"`
	// The VPC ID.
	//
	// example:
	//
	// vpc-*****
	VPCId *string `json:"VPCId,omitempty" xml:"VPCId,omitempty"`
	// The vSwitch ID.
	//
	// example:
	//
	// vsw-*********
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The zone ID of the instance.
	//
	// example:
	//
	// cn-hangzhou-a
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s CreateDBInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDBInstanceRequest) GoString() string {
	return s.String()
}

func (s *CreateDBInstanceRequest) GetAutoRenew() *bool {
	return s.AutoRenew
}

func (s *CreateDBInstanceRequest) GetCNNodeCount() *int32 {
	return s.CNNodeCount
}

func (s *CreateDBInstanceRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateDBInstanceRequest) GetCnClass() *string {
	return s.CnClass
}

func (s *CreateDBInstanceRequest) GetCpuType() *string {
	return s.CpuType
}

func (s *CreateDBInstanceRequest) GetDBNodeClass() *string {
	return s.DBNodeClass
}

func (s *CreateDBInstanceRequest) GetDBNodeCount() *int32 {
	return s.DBNodeCount
}

func (s *CreateDBInstanceRequest) GetDNNodeCount() *int32 {
	return s.DNNodeCount
}

func (s *CreateDBInstanceRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateDBInstanceRequest) GetDnClass() *string {
	return s.DnClass
}

func (s *CreateDBInstanceRequest) GetDnStorageSpace() *string {
	return s.DnStorageSpace
}

func (s *CreateDBInstanceRequest) GetEngineVersion() *string {
	return s.EngineVersion
}

func (s *CreateDBInstanceRequest) GetExtraParams() map[string]*string {
	return s.ExtraParams
}

func (s *CreateDBInstanceRequest) GetIsColumnarReadDBInstance() *bool {
	return s.IsColumnarReadDBInstance
}

func (s *CreateDBInstanceRequest) GetIsReadDBInstance() *bool {
	return s.IsReadDBInstance
}

func (s *CreateDBInstanceRequest) GetNetworkType() *string {
	return s.NetworkType
}

func (s *CreateDBInstanceRequest) GetOriginMinorVersion() *string {
	return s.OriginMinorVersion
}

func (s *CreateDBInstanceRequest) GetPayType() *string {
	return s.PayType
}

func (s *CreateDBInstanceRequest) GetPeriod() *string {
	return s.Period
}

func (s *CreateDBInstanceRequest) GetPrimaryDBInstanceName() *string {
	return s.PrimaryDBInstanceName
}

func (s *CreateDBInstanceRequest) GetPrimaryZone() *string {
	return s.PrimaryZone
}

func (s *CreateDBInstanceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateDBInstanceRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateDBInstanceRequest) GetSecondaryZone() *string {
	return s.SecondaryZone
}

func (s *CreateDBInstanceRequest) GetSeries() *string {
	return s.Series
}

func (s *CreateDBInstanceRequest) GetServerlessConfiguration() *CreateDBInstanceRequestServerlessConfiguration {
	return s.ServerlessConfiguration
}

func (s *CreateDBInstanceRequest) GetSpecCategory() *string {
	return s.SpecCategory
}

func (s *CreateDBInstanceRequest) GetSpecificationComplete() *bool {
	return s.SpecificationComplete
}

func (s *CreateDBInstanceRequest) GetStorageType() *string {
	return s.StorageType
}

func (s *CreateDBInstanceRequest) GetTertiaryZone() *string {
	return s.TertiaryZone
}

func (s *CreateDBInstanceRequest) GetTopologyType() *string {
	return s.TopologyType
}

func (s *CreateDBInstanceRequest) GetUsedTime() *int32 {
	return s.UsedTime
}

func (s *CreateDBInstanceRequest) GetVPCId() *string {
	return s.VPCId
}

func (s *CreateDBInstanceRequest) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *CreateDBInstanceRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *CreateDBInstanceRequest) SetAutoRenew(v bool) *CreateDBInstanceRequest {
	s.AutoRenew = &v
	return s
}

func (s *CreateDBInstanceRequest) SetCNNodeCount(v int32) *CreateDBInstanceRequest {
	s.CNNodeCount = &v
	return s
}

func (s *CreateDBInstanceRequest) SetClientToken(v string) *CreateDBInstanceRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateDBInstanceRequest) SetCnClass(v string) *CreateDBInstanceRequest {
	s.CnClass = &v
	return s
}

func (s *CreateDBInstanceRequest) SetCpuType(v string) *CreateDBInstanceRequest {
	s.CpuType = &v
	return s
}

func (s *CreateDBInstanceRequest) SetDBNodeClass(v string) *CreateDBInstanceRequest {
	s.DBNodeClass = &v
	return s
}

func (s *CreateDBInstanceRequest) SetDBNodeCount(v int32) *CreateDBInstanceRequest {
	s.DBNodeCount = &v
	return s
}

func (s *CreateDBInstanceRequest) SetDNNodeCount(v int32) *CreateDBInstanceRequest {
	s.DNNodeCount = &v
	return s
}

func (s *CreateDBInstanceRequest) SetDescription(v string) *CreateDBInstanceRequest {
	s.Description = &v
	return s
}

func (s *CreateDBInstanceRequest) SetDnClass(v string) *CreateDBInstanceRequest {
	s.DnClass = &v
	return s
}

func (s *CreateDBInstanceRequest) SetDnStorageSpace(v string) *CreateDBInstanceRequest {
	s.DnStorageSpace = &v
	return s
}

func (s *CreateDBInstanceRequest) SetEngineVersion(v string) *CreateDBInstanceRequest {
	s.EngineVersion = &v
	return s
}

func (s *CreateDBInstanceRequest) SetExtraParams(v map[string]*string) *CreateDBInstanceRequest {
	s.ExtraParams = v
	return s
}

func (s *CreateDBInstanceRequest) SetIsColumnarReadDBInstance(v bool) *CreateDBInstanceRequest {
	s.IsColumnarReadDBInstance = &v
	return s
}

func (s *CreateDBInstanceRequest) SetIsReadDBInstance(v bool) *CreateDBInstanceRequest {
	s.IsReadDBInstance = &v
	return s
}

func (s *CreateDBInstanceRequest) SetNetworkType(v string) *CreateDBInstanceRequest {
	s.NetworkType = &v
	return s
}

func (s *CreateDBInstanceRequest) SetOriginMinorVersion(v string) *CreateDBInstanceRequest {
	s.OriginMinorVersion = &v
	return s
}

func (s *CreateDBInstanceRequest) SetPayType(v string) *CreateDBInstanceRequest {
	s.PayType = &v
	return s
}

func (s *CreateDBInstanceRequest) SetPeriod(v string) *CreateDBInstanceRequest {
	s.Period = &v
	return s
}

func (s *CreateDBInstanceRequest) SetPrimaryDBInstanceName(v string) *CreateDBInstanceRequest {
	s.PrimaryDBInstanceName = &v
	return s
}

func (s *CreateDBInstanceRequest) SetPrimaryZone(v string) *CreateDBInstanceRequest {
	s.PrimaryZone = &v
	return s
}

func (s *CreateDBInstanceRequest) SetRegionId(v string) *CreateDBInstanceRequest {
	s.RegionId = &v
	return s
}

func (s *CreateDBInstanceRequest) SetResourceGroupId(v string) *CreateDBInstanceRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateDBInstanceRequest) SetSecondaryZone(v string) *CreateDBInstanceRequest {
	s.SecondaryZone = &v
	return s
}

func (s *CreateDBInstanceRequest) SetSeries(v string) *CreateDBInstanceRequest {
	s.Series = &v
	return s
}

func (s *CreateDBInstanceRequest) SetServerlessConfiguration(v *CreateDBInstanceRequestServerlessConfiguration) *CreateDBInstanceRequest {
	s.ServerlessConfiguration = v
	return s
}

func (s *CreateDBInstanceRequest) SetSpecCategory(v string) *CreateDBInstanceRequest {
	s.SpecCategory = &v
	return s
}

func (s *CreateDBInstanceRequest) SetSpecificationComplete(v bool) *CreateDBInstanceRequest {
	s.SpecificationComplete = &v
	return s
}

func (s *CreateDBInstanceRequest) SetStorageType(v string) *CreateDBInstanceRequest {
	s.StorageType = &v
	return s
}

func (s *CreateDBInstanceRequest) SetTertiaryZone(v string) *CreateDBInstanceRequest {
	s.TertiaryZone = &v
	return s
}

func (s *CreateDBInstanceRequest) SetTopologyType(v string) *CreateDBInstanceRequest {
	s.TopologyType = &v
	return s
}

func (s *CreateDBInstanceRequest) SetUsedTime(v int32) *CreateDBInstanceRequest {
	s.UsedTime = &v
	return s
}

func (s *CreateDBInstanceRequest) SetVPCId(v string) *CreateDBInstanceRequest {
	s.VPCId = &v
	return s
}

func (s *CreateDBInstanceRequest) SetVSwitchId(v string) *CreateDBInstanceRequest {
	s.VSwitchId = &v
	return s
}

func (s *CreateDBInstanceRequest) SetZoneId(v string) *CreateDBInstanceRequest {
	s.ZoneId = &v
	return s
}

func (s *CreateDBInstanceRequest) Validate() error {
	if s.ServerlessConfiguration != nil {
		if err := s.ServerlessConfiguration.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateDBInstanceRequestServerlessConfiguration struct {
	// The baseline PCU for the data node (DN). Valid values: 0.5 to 32, in increments of 0.5. The value is strictly verified by the backend. The agile mode only supports DN elastic scaling, and scale-to-zero is not available.
	//
	// example:
	//
	// 2
	DnBaselinePcu *float64 `json:"DnBaselinePcu,omitempty" xml:"DnBaselinePcu,omitempty"`
	// The maximum PCU for the DN. Valid values: 0.5 to 32, in increments of 0.5. The value must be greater than DnBaselinePcu and is strictly verified by the backend.
	//
	// example:
	//
	// 4
	DnMaxPcu *float64 `json:"DnMaxPcu,omitempty" xml:"DnMaxPcu,omitempty"`
	// The version of the elastic scaling rule template. This parameter must be provided together with a non-empty Rules list.
	//
	// example:
	//
	// standard-sensitive-v1
	RuleTemplateVersion *string `json:"RuleTemplateVersion,omitempty" xml:"RuleTemplateVersion,omitempty"`
	// The list of elastic scaling rules. You must specify at least one valid rule.
	Rules []*CreateDBInstanceRequestServerlessConfigurationRules `json:"Rules,omitempty" xml:"Rules,omitempty" type:"Repeated"`
	// The Serverless mode. Currently, only SENSITIVE for the Standard Edition agile mode is supported.
	//
	// example:
	//
	// SENSITIVE
	ServerlessMode *string `json:"ServerlessMode,omitempty" xml:"ServerlessMode,omitempty"`
}

func (s CreateDBInstanceRequestServerlessConfiguration) String() string {
	return dara.Prettify(s)
}

func (s CreateDBInstanceRequestServerlessConfiguration) GoString() string {
	return s.String()
}

func (s *CreateDBInstanceRequestServerlessConfiguration) GetDnBaselinePcu() *float64 {
	return s.DnBaselinePcu
}

func (s *CreateDBInstanceRequestServerlessConfiguration) GetDnMaxPcu() *float64 {
	return s.DnMaxPcu
}

func (s *CreateDBInstanceRequestServerlessConfiguration) GetRuleTemplateVersion() *string {
	return s.RuleTemplateVersion
}

func (s *CreateDBInstanceRequestServerlessConfiguration) GetRules() []*CreateDBInstanceRequestServerlessConfigurationRules {
	return s.Rules
}

func (s *CreateDBInstanceRequestServerlessConfiguration) GetServerlessMode() *string {
	return s.ServerlessMode
}

func (s *CreateDBInstanceRequestServerlessConfiguration) SetDnBaselinePcu(v float64) *CreateDBInstanceRequestServerlessConfiguration {
	s.DnBaselinePcu = &v
	return s
}

func (s *CreateDBInstanceRequestServerlessConfiguration) SetDnMaxPcu(v float64) *CreateDBInstanceRequestServerlessConfiguration {
	s.DnMaxPcu = &v
	return s
}

func (s *CreateDBInstanceRequestServerlessConfiguration) SetRuleTemplateVersion(v string) *CreateDBInstanceRequestServerlessConfiguration {
	s.RuleTemplateVersion = &v
	return s
}

func (s *CreateDBInstanceRequestServerlessConfiguration) SetRules(v []*CreateDBInstanceRequestServerlessConfigurationRules) *CreateDBInstanceRequestServerlessConfiguration {
	s.Rules = v
	return s
}

func (s *CreateDBInstanceRequestServerlessConfiguration) SetServerlessMode(v string) *CreateDBInstanceRequestServerlessConfiguration {
	s.ServerlessMode = &v
	return s
}

func (s *CreateDBInstanceRequestServerlessConfiguration) Validate() error {
	if s.Rules != nil {
		for _, item := range s.Rules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateDBInstanceRequestServerlessConfigurationRules struct {
	// The category of the elastic scaling rule. Valid values:
	//
	// - enlarge: scale-out.
	//
	// - shrink: scale-in.
	//
	// example:
	//
	// enlarge
	Category *string `json:"Category,omitempty" xml:"Category,omitempty"`
	// The list of metric expressions that trigger the rule.
	MetricExpressions []*CreateDBInstanceRequestServerlessConfigurationRulesMetricExpressions `json:"MetricExpressions,omitempty" xml:"MetricExpressions,omitempty" type:"Repeated"`
	// The rule number, which must be a positive integer.
	//
	// example:
	//
	// 1
	RuleNum *int32 `json:"RuleNum,omitempty" xml:"RuleNum,omitempty"`
	// The silence period after the rule is triggered, in seconds.
	//
	// example:
	//
	// 10
	SilencePeriod *int32 `json:"SilencePeriod,omitempty" xml:"SilencePeriod,omitempty"`
	// The size of the calculation window for the rule.
	//
	// example:
	//
	// 3
	Window *int32 `json:"Window,omitempty" xml:"Window,omitempty"`
}

func (s CreateDBInstanceRequestServerlessConfigurationRules) String() string {
	return dara.Prettify(s)
}

func (s CreateDBInstanceRequestServerlessConfigurationRules) GoString() string {
	return s.String()
}

func (s *CreateDBInstanceRequestServerlessConfigurationRules) GetCategory() *string {
	return s.Category
}

func (s *CreateDBInstanceRequestServerlessConfigurationRules) GetMetricExpressions() []*CreateDBInstanceRequestServerlessConfigurationRulesMetricExpressions {
	return s.MetricExpressions
}

func (s *CreateDBInstanceRequestServerlessConfigurationRules) GetRuleNum() *int32 {
	return s.RuleNum
}

func (s *CreateDBInstanceRequestServerlessConfigurationRules) GetSilencePeriod() *int32 {
	return s.SilencePeriod
}

func (s *CreateDBInstanceRequestServerlessConfigurationRules) GetWindow() *int32 {
	return s.Window
}

func (s *CreateDBInstanceRequestServerlessConfigurationRules) SetCategory(v string) *CreateDBInstanceRequestServerlessConfigurationRules {
	s.Category = &v
	return s
}

func (s *CreateDBInstanceRequestServerlessConfigurationRules) SetMetricExpressions(v []*CreateDBInstanceRequestServerlessConfigurationRulesMetricExpressions) *CreateDBInstanceRequestServerlessConfigurationRules {
	s.MetricExpressions = v
	return s
}

func (s *CreateDBInstanceRequestServerlessConfigurationRules) SetRuleNum(v int32) *CreateDBInstanceRequestServerlessConfigurationRules {
	s.RuleNum = &v
	return s
}

func (s *CreateDBInstanceRequestServerlessConfigurationRules) SetSilencePeriod(v int32) *CreateDBInstanceRequestServerlessConfigurationRules {
	s.SilencePeriod = &v
	return s
}

func (s *CreateDBInstanceRequestServerlessConfigurationRules) SetWindow(v int32) *CreateDBInstanceRequestServerlessConfigurationRules {
	s.Window = &v
	return s
}

func (s *CreateDBInstanceRequestServerlessConfigurationRules) Validate() error {
	if s.MetricExpressions != nil {
		for _, item := range s.MetricExpressions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateDBInstanceRequestServerlessConfigurationRulesMetricExpressions struct {
	// The name of the metric, such as cpu_usage.
	//
	// example:
	//
	// cpu_usage
	Metric *string `json:"Metric,omitempty" xml:"Metric,omitempty"`
	// The comparison operator for the metric.
	//
	// example:
	//
	// >
	Operator *string `json:"Operator,omitempty" xml:"Operator,omitempty"`
	// The threshold that triggers the metric. The CPU utilization is expressed as a percentage.
	//
	// example:
	//
	// 80
	Threshold *float64 `json:"Threshold,omitempty" xml:"Threshold,omitempty"`
}

func (s CreateDBInstanceRequestServerlessConfigurationRulesMetricExpressions) String() string {
	return dara.Prettify(s)
}

func (s CreateDBInstanceRequestServerlessConfigurationRulesMetricExpressions) GoString() string {
	return s.String()
}

func (s *CreateDBInstanceRequestServerlessConfigurationRulesMetricExpressions) GetMetric() *string {
	return s.Metric
}

func (s *CreateDBInstanceRequestServerlessConfigurationRulesMetricExpressions) GetOperator() *string {
	return s.Operator
}

func (s *CreateDBInstanceRequestServerlessConfigurationRulesMetricExpressions) GetThreshold() *float64 {
	return s.Threshold
}

func (s *CreateDBInstanceRequestServerlessConfigurationRulesMetricExpressions) SetMetric(v string) *CreateDBInstanceRequestServerlessConfigurationRulesMetricExpressions {
	s.Metric = &v
	return s
}

func (s *CreateDBInstanceRequestServerlessConfigurationRulesMetricExpressions) SetOperator(v string) *CreateDBInstanceRequestServerlessConfigurationRulesMetricExpressions {
	s.Operator = &v
	return s
}

func (s *CreateDBInstanceRequestServerlessConfigurationRulesMetricExpressions) SetThreshold(v float64) *CreateDBInstanceRequestServerlessConfigurationRulesMetricExpressions {
	s.Threshold = &v
	return s
}

func (s *CreateDBInstanceRequestServerlessConfigurationRulesMetricExpressions) Validate() error {
	return dara.Validate(s)
}

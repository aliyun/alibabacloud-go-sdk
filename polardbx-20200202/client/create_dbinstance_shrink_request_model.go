// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDBInstanceShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoRenew(v bool) *CreateDBInstanceShrinkRequest
	GetAutoRenew() *bool
	SetCNNodeCount(v int32) *CreateDBInstanceShrinkRequest
	GetCNNodeCount() *int32
	SetClientToken(v string) *CreateDBInstanceShrinkRequest
	GetClientToken() *string
	SetCnClass(v string) *CreateDBInstanceShrinkRequest
	GetCnClass() *string
	SetCpuType(v string) *CreateDBInstanceShrinkRequest
	GetCpuType() *string
	SetDBNodeClass(v string) *CreateDBInstanceShrinkRequest
	GetDBNodeClass() *string
	SetDBNodeCount(v int32) *CreateDBInstanceShrinkRequest
	GetDBNodeCount() *int32
	SetDNNodeCount(v int32) *CreateDBInstanceShrinkRequest
	GetDNNodeCount() *int32
	SetDescription(v string) *CreateDBInstanceShrinkRequest
	GetDescription() *string
	SetDnClass(v string) *CreateDBInstanceShrinkRequest
	GetDnClass() *string
	SetDnStorageSpace(v string) *CreateDBInstanceShrinkRequest
	GetDnStorageSpace() *string
	SetEngineVersion(v string) *CreateDBInstanceShrinkRequest
	GetEngineVersion() *string
	SetExtraParamsShrink(v string) *CreateDBInstanceShrinkRequest
	GetExtraParamsShrink() *string
	SetIsColumnarReadDBInstance(v bool) *CreateDBInstanceShrinkRequest
	GetIsColumnarReadDBInstance() *bool
	SetIsReadDBInstance(v bool) *CreateDBInstanceShrinkRequest
	GetIsReadDBInstance() *bool
	SetNetworkType(v string) *CreateDBInstanceShrinkRequest
	GetNetworkType() *string
	SetOriginMinorVersion(v string) *CreateDBInstanceShrinkRequest
	GetOriginMinorVersion() *string
	SetPayType(v string) *CreateDBInstanceShrinkRequest
	GetPayType() *string
	SetPeriod(v string) *CreateDBInstanceShrinkRequest
	GetPeriod() *string
	SetPrimaryDBInstanceName(v string) *CreateDBInstanceShrinkRequest
	GetPrimaryDBInstanceName() *string
	SetPrimaryZone(v string) *CreateDBInstanceShrinkRequest
	GetPrimaryZone() *string
	SetRegionId(v string) *CreateDBInstanceShrinkRequest
	GetRegionId() *string
	SetResourceGroupId(v string) *CreateDBInstanceShrinkRequest
	GetResourceGroupId() *string
	SetSecondaryZone(v string) *CreateDBInstanceShrinkRequest
	GetSecondaryZone() *string
	SetSeries(v string) *CreateDBInstanceShrinkRequest
	GetSeries() *string
	SetServerlessConfigurationShrink(v string) *CreateDBInstanceShrinkRequest
	GetServerlessConfigurationShrink() *string
	SetSpecCategory(v string) *CreateDBInstanceShrinkRequest
	GetSpecCategory() *string
	SetSpecificationComplete(v bool) *CreateDBInstanceShrinkRequest
	GetSpecificationComplete() *bool
	SetStorageType(v string) *CreateDBInstanceShrinkRequest
	GetStorageType() *string
	SetTertiaryZone(v string) *CreateDBInstanceShrinkRequest
	GetTertiaryZone() *string
	SetTopologyType(v string) *CreateDBInstanceShrinkRequest
	GetTopologyType() *string
	SetUsedTime(v int32) *CreateDBInstanceShrinkRequest
	GetUsedTime() *int32
	SetVPCId(v string) *CreateDBInstanceShrinkRequest
	GetVPCId() *string
	SetVSwitchId(v string) *CreateDBInstanceShrinkRequest
	GetVSwitchId() *string
	SetZoneId(v string) *CreateDBInstanceShrinkRequest
	GetZoneId() *string
}

type CreateDBInstanceShrinkRequest struct {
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
	ExtraParamsShrink *string `json:"ExtraParams,omitempty" xml:"ExtraParams,omitempty"`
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
	ServerlessConfigurationShrink *string `json:"ServerlessConfiguration,omitempty" xml:"ServerlessConfiguration,omitempty"`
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

func (s CreateDBInstanceShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDBInstanceShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateDBInstanceShrinkRequest) GetAutoRenew() *bool {
	return s.AutoRenew
}

func (s *CreateDBInstanceShrinkRequest) GetCNNodeCount() *int32 {
	return s.CNNodeCount
}

func (s *CreateDBInstanceShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *CreateDBInstanceShrinkRequest) GetCnClass() *string {
	return s.CnClass
}

func (s *CreateDBInstanceShrinkRequest) GetCpuType() *string {
	return s.CpuType
}

func (s *CreateDBInstanceShrinkRequest) GetDBNodeClass() *string {
	return s.DBNodeClass
}

func (s *CreateDBInstanceShrinkRequest) GetDBNodeCount() *int32 {
	return s.DBNodeCount
}

func (s *CreateDBInstanceShrinkRequest) GetDNNodeCount() *int32 {
	return s.DNNodeCount
}

func (s *CreateDBInstanceShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateDBInstanceShrinkRequest) GetDnClass() *string {
	return s.DnClass
}

func (s *CreateDBInstanceShrinkRequest) GetDnStorageSpace() *string {
	return s.DnStorageSpace
}

func (s *CreateDBInstanceShrinkRequest) GetEngineVersion() *string {
	return s.EngineVersion
}

func (s *CreateDBInstanceShrinkRequest) GetExtraParamsShrink() *string {
	return s.ExtraParamsShrink
}

func (s *CreateDBInstanceShrinkRequest) GetIsColumnarReadDBInstance() *bool {
	return s.IsColumnarReadDBInstance
}

func (s *CreateDBInstanceShrinkRequest) GetIsReadDBInstance() *bool {
	return s.IsReadDBInstance
}

func (s *CreateDBInstanceShrinkRequest) GetNetworkType() *string {
	return s.NetworkType
}

func (s *CreateDBInstanceShrinkRequest) GetOriginMinorVersion() *string {
	return s.OriginMinorVersion
}

func (s *CreateDBInstanceShrinkRequest) GetPayType() *string {
	return s.PayType
}

func (s *CreateDBInstanceShrinkRequest) GetPeriod() *string {
	return s.Period
}

func (s *CreateDBInstanceShrinkRequest) GetPrimaryDBInstanceName() *string {
	return s.PrimaryDBInstanceName
}

func (s *CreateDBInstanceShrinkRequest) GetPrimaryZone() *string {
	return s.PrimaryZone
}

func (s *CreateDBInstanceShrinkRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateDBInstanceShrinkRequest) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *CreateDBInstanceShrinkRequest) GetSecondaryZone() *string {
	return s.SecondaryZone
}

func (s *CreateDBInstanceShrinkRequest) GetSeries() *string {
	return s.Series
}

func (s *CreateDBInstanceShrinkRequest) GetServerlessConfigurationShrink() *string {
	return s.ServerlessConfigurationShrink
}

func (s *CreateDBInstanceShrinkRequest) GetSpecCategory() *string {
	return s.SpecCategory
}

func (s *CreateDBInstanceShrinkRequest) GetSpecificationComplete() *bool {
	return s.SpecificationComplete
}

func (s *CreateDBInstanceShrinkRequest) GetStorageType() *string {
	return s.StorageType
}

func (s *CreateDBInstanceShrinkRequest) GetTertiaryZone() *string {
	return s.TertiaryZone
}

func (s *CreateDBInstanceShrinkRequest) GetTopologyType() *string {
	return s.TopologyType
}

func (s *CreateDBInstanceShrinkRequest) GetUsedTime() *int32 {
	return s.UsedTime
}

func (s *CreateDBInstanceShrinkRequest) GetVPCId() *string {
	return s.VPCId
}

func (s *CreateDBInstanceShrinkRequest) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *CreateDBInstanceShrinkRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *CreateDBInstanceShrinkRequest) SetAutoRenew(v bool) *CreateDBInstanceShrinkRequest {
	s.AutoRenew = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetCNNodeCount(v int32) *CreateDBInstanceShrinkRequest {
	s.CNNodeCount = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetClientToken(v string) *CreateDBInstanceShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetCnClass(v string) *CreateDBInstanceShrinkRequest {
	s.CnClass = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetCpuType(v string) *CreateDBInstanceShrinkRequest {
	s.CpuType = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetDBNodeClass(v string) *CreateDBInstanceShrinkRequest {
	s.DBNodeClass = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetDBNodeCount(v int32) *CreateDBInstanceShrinkRequest {
	s.DBNodeCount = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetDNNodeCount(v int32) *CreateDBInstanceShrinkRequest {
	s.DNNodeCount = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetDescription(v string) *CreateDBInstanceShrinkRequest {
	s.Description = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetDnClass(v string) *CreateDBInstanceShrinkRequest {
	s.DnClass = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetDnStorageSpace(v string) *CreateDBInstanceShrinkRequest {
	s.DnStorageSpace = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetEngineVersion(v string) *CreateDBInstanceShrinkRequest {
	s.EngineVersion = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetExtraParamsShrink(v string) *CreateDBInstanceShrinkRequest {
	s.ExtraParamsShrink = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetIsColumnarReadDBInstance(v bool) *CreateDBInstanceShrinkRequest {
	s.IsColumnarReadDBInstance = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetIsReadDBInstance(v bool) *CreateDBInstanceShrinkRequest {
	s.IsReadDBInstance = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetNetworkType(v string) *CreateDBInstanceShrinkRequest {
	s.NetworkType = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetOriginMinorVersion(v string) *CreateDBInstanceShrinkRequest {
	s.OriginMinorVersion = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetPayType(v string) *CreateDBInstanceShrinkRequest {
	s.PayType = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetPeriod(v string) *CreateDBInstanceShrinkRequest {
	s.Period = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetPrimaryDBInstanceName(v string) *CreateDBInstanceShrinkRequest {
	s.PrimaryDBInstanceName = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetPrimaryZone(v string) *CreateDBInstanceShrinkRequest {
	s.PrimaryZone = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetRegionId(v string) *CreateDBInstanceShrinkRequest {
	s.RegionId = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetResourceGroupId(v string) *CreateDBInstanceShrinkRequest {
	s.ResourceGroupId = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetSecondaryZone(v string) *CreateDBInstanceShrinkRequest {
	s.SecondaryZone = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetSeries(v string) *CreateDBInstanceShrinkRequest {
	s.Series = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetServerlessConfigurationShrink(v string) *CreateDBInstanceShrinkRequest {
	s.ServerlessConfigurationShrink = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetSpecCategory(v string) *CreateDBInstanceShrinkRequest {
	s.SpecCategory = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetSpecificationComplete(v bool) *CreateDBInstanceShrinkRequest {
	s.SpecificationComplete = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetStorageType(v string) *CreateDBInstanceShrinkRequest {
	s.StorageType = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetTertiaryZone(v string) *CreateDBInstanceShrinkRequest {
	s.TertiaryZone = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetTopologyType(v string) *CreateDBInstanceShrinkRequest {
	s.TopologyType = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetUsedTime(v int32) *CreateDBInstanceShrinkRequest {
	s.UsedTime = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetVPCId(v string) *CreateDBInstanceShrinkRequest {
	s.VPCId = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetVSwitchId(v string) *CreateDBInstanceShrinkRequest {
	s.VSwitchId = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) SetZoneId(v string) *CreateDBInstanceShrinkRequest {
	s.ZoneId = &v
	return s
}

func (s *CreateDBInstanceShrinkRequest) Validate() error {
	return dara.Validate(s)
}

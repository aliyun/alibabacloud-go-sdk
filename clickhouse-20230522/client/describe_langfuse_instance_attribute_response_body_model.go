// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeLangfuseInstanceAttributeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *DescribeLangfuseInstanceAttributeResponseBodyData) *DescribeLangfuseInstanceAttributeResponseBody
	GetData() *DescribeLangfuseInstanceAttributeResponseBodyData
	SetRequestId(v string) *DescribeLangfuseInstanceAttributeResponseBody
	GetRequestId() *string
}

type DescribeLangfuseInstanceAttributeResponseBody struct {
	// The response data.
	Data *DescribeLangfuseInstanceAttributeResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 2FED790E-FB61-4721-8C1C-07C627FA5A19
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeLangfuseInstanceAttributeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeLangfuseInstanceAttributeResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeLangfuseInstanceAttributeResponseBody) GetData() *DescribeLangfuseInstanceAttributeResponseBodyData {
	return s.Data
}

func (s *DescribeLangfuseInstanceAttributeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeLangfuseInstanceAttributeResponseBody) SetData(v *DescribeLangfuseInstanceAttributeResponseBodyData) *DescribeLangfuseInstanceAttributeResponseBody {
	s.Data = v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBody) SetRequestId(v string) *DescribeLangfuseInstanceAttributeResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeLangfuseInstanceAttributeResponseBodyData struct {
	// The name of the associated AI gateway instance. The format is cgw- followed by 16 hexadecimal characters. If no AI gateway is associated, an empty value is returned.
	//
	// example:
	//
	// cgw-3f7a1c9e2b4d6058
	AiGatewayInstanceName *string `json:"AiGatewayInstanceName,omitempty" xml:"AiGatewayInstanceName,omitempty"`
	// The billing method.
	//
	// example:
	//
	// POSTPAY
	ChargeType *string `json:"ChargeType,omitempty" xml:"ChargeType,omitempty"`
	// The name of the ApsaraDB for ClickHouse database used by Langfuse.
	//
	// example:
	//
	// langfuse
	ClickhouseDatabase *string `json:"ClickhouseDatabase,omitempty" xml:"ClickhouseDatabase,omitempty"`
	// The ID of the ApsaraDB for ClickHouse instance used by the Langfuse instance.
	//
	// example:
	//
	// cc-abcd1234
	ClickhouseInstanceId *string `json:"ClickhouseInstanceId,omitempty" xml:"ClickhouseInstanceId,omitempty"`
	// The type of the ApsaraDB for ClickHouse instance used by Langfuse, such as Enterprise Edition or Community Edition.
	//
	// example:
	//
	// enterprise
	ClickhouseInstanceType *string `json:"ClickhouseInstanceType,omitempty" xml:"ClickhouseInstanceType,omitempty"`
	// The creation time of the cluster. Format: yyyy-MM-ddTHH:mm:ssZ.
	//
	// example:
	//
	// 2023-09-14T08:14:48Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The cluster ID.
	//
	// example:
	//
	// cc-bp100p4q1g9z3****
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The zone deployment status of the cluster. Valid values:
	//
	// - single_az: The server is deployed to the primary zone specified by ZoneId.
	//
	// - multi_az: The server is deployed to multiple zones specified by MultiZones.
	//
	// The keeper is always deployed to multiple zones specified by MultiZones.
	//
	// example:
	//
	// single_az
	DeploySchema *string `json:"DeploySchema,omitempty" xml:"DeploySchema,omitempty"`
	// The cluster description.
	//
	// example:
	//
	// Cluster test
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Specifies whether registration through the Langfuse UI is disabled. Valid values:
	//
	// - true: Registration is disabled.
	//
	// - false: Registration is allowed.
	//
	// If this parameter is not specified, false is returned.
	DisableSignup *bool `json:"DisableSignup,omitempty" xml:"DisableSignup,omitempty"`
	// Specifies whether logon with a username and password is disabled. Valid values:
	//
	// - true: Logon with a username and password is disabled.
	//
	// - false: Logon with a username and password is allowed.
	//
	// If this parameter is not specified, false is returned. After logon with a username and password is disabled, users can only log on through SSO.
	DisableUsernamePassword *bool `json:"DisableUsernamePassword,omitempty" xml:"DisableUsernamePassword,omitempty"`
	// The engine type.
	//
	// example:
	//
	// clickhouse
	Engine *string `json:"Engine,omitempty" xml:"Engine,omitempty"`
	// The DPI engine version.
	//
	// example:
	//
	// 23.8
	EngineVersion *string `json:"EngineVersion,omitempty" xml:"EngineVersion,omitempty"`
	// The expiration time of the cluster. Format: yyyy-MM-ddTHH:mm:ssZ.
	//
	// > For pay-as-you-go clusters, no expiration time is available and an empty value is returned.
	//
	// example:
	//
	// 2024-04-17T08:14:48Z
	ExpireTime *string `json:"ExpireTime,omitempty" xml:"ExpireTime,omitempty"`
	// The instance class. Valid values:
	//
	// - enterprise: Enterprise Edition.
	//
	// example:
	//
	// enterprise
	InstanceClass *string `json:"InstanceClass,omitempty" xml:"InstanceClass,omitempty"`
	// The latest minor engine version.
	//
	// example:
	//
	// 23.8.1.41495_6
	LatestEngineMinorVersion *string `json:"LatestEngineMinorVersion,omitempty" xml:"LatestEngineMinorVersion,omitempty"`
	// The lock mode of the cluster.
	//
	// example:
	//
	// 0
	LockMode *string `json:"LockMode,omitempty" xml:"LockMode,omitempty"`
	// The reason why the cluster is locked.
	//
	// example:
	//
	// nolock
	LockReason *string `json:"LockReason,omitempty" xml:"LockReason,omitempty"`
	// The type of the logon access endpoint, which determines whether the public endpoint or the VPC internal endpoint is used as the base URL for SSO callbacks. Valid values:
	//
	// - public: The public endpoint.
	//
	// - vpc: The VPC internal endpoint.
	//
	// If this parameter is not specified, public is returned.
	//
	// example:
	//
	// public
	LoginEndpointType *string `json:"LoginEndpointType,omitempty" xml:"LoginEndpointType,omitempty"`
	// The end time of the maintenance window.
	//
	// example:
	//
	// 12:00Z
	MaintainEndTime *string `json:"MaintainEndTime,omitempty" xml:"MaintainEndTime,omitempty"`
	// The start time of the maintenance window.
	//
	// example:
	//
	// 11:00Z
	MaintainStartTime *string `json:"MaintainStartTime,omitempty" xml:"MaintainStartTime,omitempty"`
	// The multi-zone information.
	MultiZones []*DescribeLangfuseInstanceAttributeResponseBodyDataMultiZones `json:"MultiZones,omitempty" xml:"MultiZones,omitempty" type:"Repeated"`
	// The number of nodes.
	//
	// example:
	//
	// 2
	NodeCount *int64 `json:"NodeCount,omitempty" xml:"NodeCount,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The resource group ID.
	//
	// example:
	//
	// rg-acfmzygvt54****
	ResourceGroupId *string `json:"ResourceGroupId,omitempty" xml:"ResourceGroupId,omitempty"`
	// The instance status.
	//
	// example:
	//
	// ACTIVATION
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The scheduled switchover time for the upgrade last requested by calling UpgradeLangfuseMinorVersion. Format: yyyy-MM-ddTHH:mm:ssZ (UTC). If no upgrade is scheduled, an empty value is returned.
	//
	// example:
	//
	// 2026-05-10T05:00:00Z
	UpgradeSwitchTime *string `json:"UpgradeSwitchTime,omitempty" xml:"UpgradeSwitchTime,omitempty"`
	// The vSwitch ID.
	//
	// example:
	//
	// vsw-uf67ij56zm9x4uc6hmilg
	VSwitchId *string `json:"VSwitchId,omitempty" xml:"VSwitchId,omitempty"`
	// The ID of the virtual private cloud (VPC).
	//
	// example:
	//
	// vpc-wz9duj8xd6r1gzhsg*****
	VpcId *string `json:"VpcId,omitempty" xml:"VpcId,omitempty"`
	// The zone ID.
	//
	// example:
	//
	// cn-hangzhou-h
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s DescribeLangfuseInstanceAttributeResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s DescribeLangfuseInstanceAttributeResponseBodyData) GoString() string {
	return s.String()
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetAiGatewayInstanceName() *string {
	return s.AiGatewayInstanceName
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetChargeType() *string {
	return s.ChargeType
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetClickhouseDatabase() *string {
	return s.ClickhouseDatabase
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetClickhouseInstanceId() *string {
	return s.ClickhouseInstanceId
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetClickhouseInstanceType() *string {
	return s.ClickhouseInstanceType
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetCreateTime() *string {
	return s.CreateTime
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetDeploySchema() *string {
	return s.DeploySchema
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetDisableSignup() *bool {
	return s.DisableSignup
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetDisableUsernamePassword() *bool {
	return s.DisableUsernamePassword
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetEngine() *string {
	return s.Engine
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetEngineVersion() *string {
	return s.EngineVersion
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetExpireTime() *string {
	return s.ExpireTime
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetInstanceClass() *string {
	return s.InstanceClass
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetLatestEngineMinorVersion() *string {
	return s.LatestEngineMinorVersion
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetLockMode() *string {
	return s.LockMode
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetLockReason() *string {
	return s.LockReason
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetLoginEndpointType() *string {
	return s.LoginEndpointType
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetMaintainEndTime() *string {
	return s.MaintainEndTime
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetMaintainStartTime() *string {
	return s.MaintainStartTime
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetMultiZones() []*DescribeLangfuseInstanceAttributeResponseBodyDataMultiZones {
	return s.MultiZones
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetNodeCount() *int64 {
	return s.NodeCount
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetResourceGroupId() *string {
	return s.ResourceGroupId
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetUpgradeSwitchTime() *string {
	return s.UpgradeSwitchTime
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetVpcId() *string {
	return s.VpcId
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) GetZoneId() *string {
	return s.ZoneId
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetAiGatewayInstanceName(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.AiGatewayInstanceName = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetChargeType(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.ChargeType = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetClickhouseDatabase(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.ClickhouseDatabase = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetClickhouseInstanceId(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.ClickhouseInstanceId = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetClickhouseInstanceType(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.ClickhouseInstanceType = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetCreateTime(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.CreateTime = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetDBInstanceId(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.DBInstanceId = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetDeploySchema(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.DeploySchema = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetDescription(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.Description = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetDisableSignup(v bool) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.DisableSignup = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetDisableUsernamePassword(v bool) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.DisableUsernamePassword = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetEngine(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.Engine = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetEngineVersion(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.EngineVersion = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetExpireTime(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.ExpireTime = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetInstanceClass(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.InstanceClass = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetLatestEngineMinorVersion(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.LatestEngineMinorVersion = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetLockMode(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.LockMode = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetLockReason(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.LockReason = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetLoginEndpointType(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.LoginEndpointType = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetMaintainEndTime(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.MaintainEndTime = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetMaintainStartTime(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.MaintainStartTime = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetMultiZones(v []*DescribeLangfuseInstanceAttributeResponseBodyDataMultiZones) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.MultiZones = v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetNodeCount(v int64) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.NodeCount = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetRegionId(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetResourceGroupId(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.ResourceGroupId = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetStatus(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.Status = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetUpgradeSwitchTime(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.UpgradeSwitchTime = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetVSwitchId(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.VSwitchId = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetVpcId(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.VpcId = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) SetZoneId(v string) *DescribeLangfuseInstanceAttributeResponseBodyData {
	s.ZoneId = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyData) Validate() error {
	if s.MultiZones != nil {
		for _, item := range s.MultiZones {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeLangfuseInstanceAttributeResponseBodyDataMultiZones struct {
	// The vSwitch ID.
	VSwitchIds []*string `json:"VSwitchIds,omitempty" xml:"VSwitchIds,omitempty" type:"Repeated"`
	// The zone ID.
	//
	// example:
	//
	// cn-hangzhou-h
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s DescribeLangfuseInstanceAttributeResponseBodyDataMultiZones) String() string {
	return dara.Prettify(s)
}

func (s DescribeLangfuseInstanceAttributeResponseBodyDataMultiZones) GoString() string {
	return s.String()
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyDataMultiZones) GetVSwitchIds() []*string {
	return s.VSwitchIds
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyDataMultiZones) GetZoneId() *string {
	return s.ZoneId
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyDataMultiZones) SetVSwitchIds(v []*string) *DescribeLangfuseInstanceAttributeResponseBodyDataMultiZones {
	s.VSwitchIds = v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyDataMultiZones) SetZoneId(v string) *DescribeLangfuseInstanceAttributeResponseBodyDataMultiZones {
	s.ZoneId = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponseBodyDataMultiZones) Validate() error {
	return dara.Validate(s)
}

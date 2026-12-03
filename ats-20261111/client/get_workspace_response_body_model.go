// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetWorkspaceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetWorkspaceResponseBodyData) *GetWorkspaceResponseBody
	GetData() *GetWorkspaceResponseBodyData
	SetRequestId(v string) *GetWorkspaceResponseBody
	GetRequestId() *string
}

type GetWorkspaceResponseBody struct {
	// 本次操作返回的业务数据，字段含义见下级参数。
	//
	// This parameter is required.
	Data *GetWorkspaceResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 请求的唯一标识，可用于定位本次调用。
	//
	// This parameter is required.
	//
	// example:
	//
	// 072a44b4-39bf-52c5-8427-55e9e2636c18
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetWorkspaceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBody) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBody) GetData() *GetWorkspaceResponseBodyData {
	return s.Data
}

func (s *GetWorkspaceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetWorkspaceResponseBody) SetData(v *GetWorkspaceResponseBodyData) *GetWorkspaceResponseBody {
	s.Data = v
	return s
}

func (s *GetWorkspaceResponseBody) SetRequestId(v string) *GetWorkspaceResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetWorkspaceResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetWorkspaceResponseBodyData struct {
	// 当前对象或工作空间支持的操作能力。
	//
	// This parameter is required.
	Capabilities *GetWorkspaceResponseBodyDataCapabilities `json:"Capabilities,omitempty" xml:"Capabilities,omitempty" type:"Struct"`
	// 客户VPC ID。
	//
	// example:
	//
	// vpc-bp1example00000000001
	CustomerVpcId *string `json:"CustomerVpcId,omitempty" xml:"CustomerVpcId,omitempty"`
	// 客户VPC地域。
	//
	// example:
	//
	// cn-hangzhou
	CustomerVpcRegion *string `json:"CustomerVpcRegion,omitempty" xml:"CustomerVpcRegion,omitempty"`
	// 对该条目内容或用途的说明。
	//
	// example:
	//
	// 验证测试环境中的登录功能
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// 限制。
	//
	// This parameter is required.
	Limits *GetWorkspaceResponseBodyDataLimits `json:"Limits,omitempty" xml:"Limits,omitempty" type:"Struct"`
	// 名称。
	//
	// This parameter is required.
	//
	// example:
	//
	// 登录回归
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// 工作空间私网接入准备状态。
	PrivateNetworkSetup *GetWorkspaceResponseBodyDataPrivateNetworkSetup `json:"PrivateNetworkSetup,omitempty" xml:"PrivateNetworkSetup,omitempty" type:"Struct"`
	// 地域 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// 修订版本。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Revision *string `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// 测试网络。
	TestNetwork *GetWorkspaceResponseBodyDataTestNetwork `json:"TestNetwork,omitempty" xml:"TestNetwork,omitempty" type:"Struct"`
	// 工作空间 ID。使用目标工作空间的标识，可从 ListWorkspaces 的返回结果获取。
	//
	// This parameter is required.
	//
	// example:
	//
	// de608ced-5ecb-5e84-bb6a-ce3147af80f9
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s GetWorkspaceResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyData) GetCapabilities() *GetWorkspaceResponseBodyDataCapabilities {
	return s.Capabilities
}

func (s *GetWorkspaceResponseBodyData) GetCustomerVpcId() *string {
	return s.CustomerVpcId
}

func (s *GetWorkspaceResponseBodyData) GetCustomerVpcRegion() *string {
	return s.CustomerVpcRegion
}

func (s *GetWorkspaceResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *GetWorkspaceResponseBodyData) GetLimits() *GetWorkspaceResponseBodyDataLimits {
	return s.Limits
}

func (s *GetWorkspaceResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetWorkspaceResponseBodyData) GetPrivateNetworkSetup() *GetWorkspaceResponseBodyDataPrivateNetworkSetup {
	return s.PrivateNetworkSetup
}

func (s *GetWorkspaceResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *GetWorkspaceResponseBodyData) GetRevision() *string {
	return s.Revision
}

func (s *GetWorkspaceResponseBodyData) GetTestNetwork() *GetWorkspaceResponseBodyDataTestNetwork {
	return s.TestNetwork
}

func (s *GetWorkspaceResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *GetWorkspaceResponseBodyData) SetCapabilities(v *GetWorkspaceResponseBodyDataCapabilities) *GetWorkspaceResponseBodyData {
	s.Capabilities = v
	return s
}

func (s *GetWorkspaceResponseBodyData) SetCustomerVpcId(v string) *GetWorkspaceResponseBodyData {
	s.CustomerVpcId = &v
	return s
}

func (s *GetWorkspaceResponseBodyData) SetCustomerVpcRegion(v string) *GetWorkspaceResponseBodyData {
	s.CustomerVpcRegion = &v
	return s
}

func (s *GetWorkspaceResponseBodyData) SetDescription(v string) *GetWorkspaceResponseBodyData {
	s.Description = &v
	return s
}

func (s *GetWorkspaceResponseBodyData) SetLimits(v *GetWorkspaceResponseBodyDataLimits) *GetWorkspaceResponseBodyData {
	s.Limits = v
	return s
}

func (s *GetWorkspaceResponseBodyData) SetName(v string) *GetWorkspaceResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetWorkspaceResponseBodyData) SetPrivateNetworkSetup(v *GetWorkspaceResponseBodyDataPrivateNetworkSetup) *GetWorkspaceResponseBodyData {
	s.PrivateNetworkSetup = v
	return s
}

func (s *GetWorkspaceResponseBodyData) SetRegionId(v string) *GetWorkspaceResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *GetWorkspaceResponseBodyData) SetRevision(v string) *GetWorkspaceResponseBodyData {
	s.Revision = &v
	return s
}

func (s *GetWorkspaceResponseBodyData) SetTestNetwork(v *GetWorkspaceResponseBodyDataTestNetwork) *GetWorkspaceResponseBodyData {
	s.TestNetwork = v
	return s
}

func (s *GetWorkspaceResponseBodyData) SetWorkspaceId(v string) *GetWorkspaceResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *GetWorkspaceResponseBodyData) Validate() error {
	if s.Capabilities != nil {
		if err := s.Capabilities.Validate(); err != nil {
			return err
		}
	}
	if s.Limits != nil {
		if err := s.Limits.Validate(); err != nil {
			return err
		}
	}
	if s.PrivateNetworkSetup != nil {
		if err := s.PrivateNetworkSetup.Validate(); err != nil {
			return err
		}
	}
	if s.TestNetwork != nil {
		if err := s.TestNetwork.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetWorkspaceResponseBodyDataCapabilities struct {
	// 操作列表。
	//
	// This parameter is required.
	Actions []*string `json:"Actions,omitempty" xml:"Actions,omitempty" type:"Repeated"`
	// 对象类型列表。
	ObjectTypes []*GetWorkspaceResponseBodyDataCapabilitiesObjectTypes `json:"ObjectTypes,omitempty" xml:"ObjectTypes,omitempty" type:"Repeated"`
	// 协议版本。
	//
	// example:
	//
	// 1.0
	ProtocolVersion *string `json:"ProtocolVersion,omitempty" xml:"ProtocolVersion,omitempty"`
	// 运行时输入版本。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	RuntimeInputVersion *int64 `json:"RuntimeInputVersion,omitempty" xml:"RuntimeInputVersion,omitempty"`
	// 是否支持事件恢复。
	//
	// This parameter is required.
	SupportsEventResume *bool `json:"SupportsEventResume,omitempty" xml:"SupportsEventResume,omitempty"`
	// 上传用途列表。
	UploadPurposes []*string `json:"UploadPurposes,omitempty" xml:"UploadPurposes,omitempty" type:"Repeated"`
}

func (s GetWorkspaceResponseBodyDataCapabilities) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataCapabilities) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataCapabilities) GetActions() []*string {
	return s.Actions
}

func (s *GetWorkspaceResponseBodyDataCapabilities) GetObjectTypes() []*GetWorkspaceResponseBodyDataCapabilitiesObjectTypes {
	return s.ObjectTypes
}

func (s *GetWorkspaceResponseBodyDataCapabilities) GetProtocolVersion() *string {
	return s.ProtocolVersion
}

func (s *GetWorkspaceResponseBodyDataCapabilities) GetRuntimeInputVersion() *int64 {
	return s.RuntimeInputVersion
}

func (s *GetWorkspaceResponseBodyDataCapabilities) GetSupportsEventResume() *bool {
	return s.SupportsEventResume
}

func (s *GetWorkspaceResponseBodyDataCapabilities) GetUploadPurposes() []*string {
	return s.UploadPurposes
}

func (s *GetWorkspaceResponseBodyDataCapabilities) SetActions(v []*string) *GetWorkspaceResponseBodyDataCapabilities {
	s.Actions = v
	return s
}

func (s *GetWorkspaceResponseBodyDataCapabilities) SetObjectTypes(v []*GetWorkspaceResponseBodyDataCapabilitiesObjectTypes) *GetWorkspaceResponseBodyDataCapabilities {
	s.ObjectTypes = v
	return s
}

func (s *GetWorkspaceResponseBodyDataCapabilities) SetProtocolVersion(v string) *GetWorkspaceResponseBodyDataCapabilities {
	s.ProtocolVersion = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataCapabilities) SetRuntimeInputVersion(v int64) *GetWorkspaceResponseBodyDataCapabilities {
	s.RuntimeInputVersion = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataCapabilities) SetSupportsEventResume(v bool) *GetWorkspaceResponseBodyDataCapabilities {
	s.SupportsEventResume = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataCapabilities) SetUploadPurposes(v []*string) *GetWorkspaceResponseBodyDataCapabilities {
	s.UploadPurposes = v
	return s
}

func (s *GetWorkspaceResponseBodyDataCapabilities) Validate() error {
	if s.ObjectTypes != nil {
		for _, item := range s.ObjectTypes {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetWorkspaceResponseBodyDataCapabilitiesObjectTypes struct {
	// 测试对象所属类型，用于区分 Web 应用、服务、智能体或技能。
	//
	// This parameter is required.
	//
	// example:
	//
	// web_app
	ObjectType *string `json:"ObjectType,omitempty" xml:"ObjectType,omitempty"`
	// 是否支持基于该对象生成测试用例。
	//
	// This parameter is required.
	SupportsCaseGeneration *bool `json:"SupportsCaseGeneration,omitempty" xml:"SupportsCaseGeneration,omitempty"`
	// 是否支持通过对话发起测试。
	//
	// This parameter is required.
	SupportsConversationTesting *bool `json:"SupportsConversationTesting,omitempty" xml:"SupportsConversationTesting,omitempty"`
	// 是否支持使用结构化测试任务。
	//
	// This parameter is required.
	SupportsStructuredTesting *bool `json:"SupportsStructuredTesting,omitempty" xml:"SupportsStructuredTesting,omitempty"`
}

func (s GetWorkspaceResponseBodyDataCapabilitiesObjectTypes) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataCapabilitiesObjectTypes) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataCapabilitiesObjectTypes) GetObjectType() *string {
	return s.ObjectType
}

func (s *GetWorkspaceResponseBodyDataCapabilitiesObjectTypes) GetSupportsCaseGeneration() *bool {
	return s.SupportsCaseGeneration
}

func (s *GetWorkspaceResponseBodyDataCapabilitiesObjectTypes) GetSupportsConversationTesting() *bool {
	return s.SupportsConversationTesting
}

func (s *GetWorkspaceResponseBodyDataCapabilitiesObjectTypes) GetSupportsStructuredTesting() *bool {
	return s.SupportsStructuredTesting
}

func (s *GetWorkspaceResponseBodyDataCapabilitiesObjectTypes) SetObjectType(v string) *GetWorkspaceResponseBodyDataCapabilitiesObjectTypes {
	s.ObjectType = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataCapabilitiesObjectTypes) SetSupportsCaseGeneration(v bool) *GetWorkspaceResponseBodyDataCapabilitiesObjectTypes {
	s.SupportsCaseGeneration = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataCapabilitiesObjectTypes) SetSupportsConversationTesting(v bool) *GetWorkspaceResponseBodyDataCapabilitiesObjectTypes {
	s.SupportsConversationTesting = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataCapabilitiesObjectTypes) SetSupportsStructuredTesting(v bool) *GetWorkspaceResponseBodyDataCapabilitiesObjectTypes {
	s.SupportsStructuredTesting = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataCapabilitiesObjectTypes) Validate() error {
	return dara.Validate(s)
}

type GetWorkspaceResponseBodyDataLimits struct {
	// 最大输入字符数。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	MaxInputCharacters *int64 `json:"MaxInputCharacters,omitempty" xml:"MaxInputCharacters,omitempty"`
	// 最大响应字节数，单位为字节。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	MaxResponseBytes *int64 `json:"MaxResponseBytes,omitempty" xml:"MaxResponseBytes,omitempty"`
	// 单页最多返回的记录数。
	//
	// example:
	//
	// 100
	MaxResults *int64 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// 流最大秒数，单位为秒。
	//
	// This parameter is required.
	//
	// example:
	//
	// 60
	StreamMaxSeconds *int64 `json:"StreamMaxSeconds,omitempty" xml:"StreamMaxSeconds,omitempty"`
}

func (s GetWorkspaceResponseBodyDataLimits) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataLimits) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataLimits) GetMaxInputCharacters() *int64 {
	return s.MaxInputCharacters
}

func (s *GetWorkspaceResponseBodyDataLimits) GetMaxResponseBytes() *int64 {
	return s.MaxResponseBytes
}

func (s *GetWorkspaceResponseBodyDataLimits) GetMaxResults() *int64 {
	return s.MaxResults
}

func (s *GetWorkspaceResponseBodyDataLimits) GetStreamMaxSeconds() *int64 {
	return s.StreamMaxSeconds
}

func (s *GetWorkspaceResponseBodyDataLimits) SetMaxInputCharacters(v int64) *GetWorkspaceResponseBodyDataLimits {
	s.MaxInputCharacters = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataLimits) SetMaxResponseBytes(v int64) *GetWorkspaceResponseBodyDataLimits {
	s.MaxResponseBytes = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataLimits) SetMaxResults(v int64) *GetWorkspaceResponseBodyDataLimits {
	s.MaxResults = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataLimits) SetStreamMaxSeconds(v int64) *GetWorkspaceResponseBodyDataLimits {
	s.StreamMaxSeconds = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataLimits) Validate() error {
	return dara.Validate(s)
}

type GetWorkspaceResponseBodyDataPrivateNetworkSetup struct {
	// 探测或业务流量使用的源地址网段，采用 CIDR 表示。
	SourceCidrs []*string `json:"SourceCidrs,omitempty" xml:"SourceCidrs,omitempty" type:"Repeated"`
	// 状态。
	//
	// This parameter is required.
	//
	// example:
	//
	// PREPARING
	State *string `json:"State,omitempty" xml:"State,omitempty"`
}

func (s GetWorkspaceResponseBodyDataPrivateNetworkSetup) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataPrivateNetworkSetup) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataPrivateNetworkSetup) GetSourceCidrs() []*string {
	return s.SourceCidrs
}

func (s *GetWorkspaceResponseBodyDataPrivateNetworkSetup) GetState() *string {
	return s.State
}

func (s *GetWorkspaceResponseBodyDataPrivateNetworkSetup) SetSourceCidrs(v []*string) *GetWorkspaceResponseBodyDataPrivateNetworkSetup {
	s.SourceCidrs = v
	return s
}

func (s *GetWorkspaceResponseBodyDataPrivateNetworkSetup) SetState(v string) *GetWorkspaceResponseBodyDataPrivateNetworkSetup {
	s.State = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataPrivateNetworkSetup) Validate() error {
	return dara.Validate(s)
}

type GetWorkspaceResponseBodyDataTestNetwork struct {
	// 受影响的任务列表。
	AffectedTasks []*GetWorkspaceResponseBodyDataTestNetworkAffectedTasks `json:"AffectedTasks,omitempty" xml:"AffectedTasks,omitempty" type:"Repeated"`
	// 模式。
	//
	// This parameter is required.
	//
	// example:
	//
	// SELECTED
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// 探测目标列表。
	ProbeTargets []*GetWorkspaceResponseBodyDataTestNetworkProbeTargets `json:"ProbeTargets,omitempty" xml:"ProbeTargets,omitempty" type:"Repeated"`
	// 就绪交换机 ID 列表。
	//
	// This parameter is required.
	ReadySwitchIds []*string `json:"ReadySwitchIds,omitempty" xml:"ReadySwitchIds,omitempty" type:"Repeated"`
	// 修订版本。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
	// 路由错误。
	//
	// example:
	//
	// 目标路由尚未就绪
	RouteError *string `json:"RouteError,omitempty" xml:"RouteError,omitempty"`
	// 路由修订版本。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	RouteRevision *int64 `json:"RouteRevision,omitempty" xml:"RouteRevision,omitempty"`
	// 路由状态。
	//
	// This parameter is required.
	//
	// example:
	//
	// READY
	RouteState *string `json:"RouteState,omitempty" xml:"RouteState,omitempty"`
	// 安全分组 ID 列表。
	//
	// This parameter is required.
	SecurityGroupIds []*string `json:"SecurityGroupIds,omitempty" xml:"SecurityGroupIds,omitempty" type:"Repeated"`
	// 交换机列表。
	//
	// This parameter is required.
	Switches []*GetWorkspaceResponseBodyDataTestNetworkSwitches `json:"Switches,omitempty" xml:"Switches,omitempty" type:"Repeated"`
	// 已验证路由修订版本。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	VerifiedRouteRevision *int64 `json:"VerifiedRouteRevision,omitempty" xml:"VerifiedRouteRevision,omitempty"`
}

func (s GetWorkspaceResponseBodyDataTestNetwork) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataTestNetwork) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataTestNetwork) GetAffectedTasks() []*GetWorkspaceResponseBodyDataTestNetworkAffectedTasks {
	return s.AffectedTasks
}

func (s *GetWorkspaceResponseBodyDataTestNetwork) GetMode() *string {
	return s.Mode
}

func (s *GetWorkspaceResponseBodyDataTestNetwork) GetProbeTargets() []*GetWorkspaceResponseBodyDataTestNetworkProbeTargets {
	return s.ProbeTargets
}

func (s *GetWorkspaceResponseBodyDataTestNetwork) GetReadySwitchIds() []*string {
	return s.ReadySwitchIds
}

func (s *GetWorkspaceResponseBodyDataTestNetwork) GetRevision() *int64 {
	return s.Revision
}

func (s *GetWorkspaceResponseBodyDataTestNetwork) GetRouteError() *string {
	return s.RouteError
}

func (s *GetWorkspaceResponseBodyDataTestNetwork) GetRouteRevision() *int64 {
	return s.RouteRevision
}

func (s *GetWorkspaceResponseBodyDataTestNetwork) GetRouteState() *string {
	return s.RouteState
}

func (s *GetWorkspaceResponseBodyDataTestNetwork) GetSecurityGroupIds() []*string {
	return s.SecurityGroupIds
}

func (s *GetWorkspaceResponseBodyDataTestNetwork) GetSwitches() []*GetWorkspaceResponseBodyDataTestNetworkSwitches {
	return s.Switches
}

func (s *GetWorkspaceResponseBodyDataTestNetwork) GetVerifiedRouteRevision() *int64 {
	return s.VerifiedRouteRevision
}

func (s *GetWorkspaceResponseBodyDataTestNetwork) SetAffectedTasks(v []*GetWorkspaceResponseBodyDataTestNetworkAffectedTasks) *GetWorkspaceResponseBodyDataTestNetwork {
	s.AffectedTasks = v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetwork) SetMode(v string) *GetWorkspaceResponseBodyDataTestNetwork {
	s.Mode = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetwork) SetProbeTargets(v []*GetWorkspaceResponseBodyDataTestNetworkProbeTargets) *GetWorkspaceResponseBodyDataTestNetwork {
	s.ProbeTargets = v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetwork) SetReadySwitchIds(v []*string) *GetWorkspaceResponseBodyDataTestNetwork {
	s.ReadySwitchIds = v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetwork) SetRevision(v int64) *GetWorkspaceResponseBodyDataTestNetwork {
	s.Revision = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetwork) SetRouteError(v string) *GetWorkspaceResponseBodyDataTestNetwork {
	s.RouteError = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetwork) SetRouteRevision(v int64) *GetWorkspaceResponseBodyDataTestNetwork {
	s.RouteRevision = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetwork) SetRouteState(v string) *GetWorkspaceResponseBodyDataTestNetwork {
	s.RouteState = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetwork) SetSecurityGroupIds(v []*string) *GetWorkspaceResponseBodyDataTestNetwork {
	s.SecurityGroupIds = v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetwork) SetSwitches(v []*GetWorkspaceResponseBodyDataTestNetworkSwitches) *GetWorkspaceResponseBodyDataTestNetwork {
	s.Switches = v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetwork) SetVerifiedRouteRevision(v int64) *GetWorkspaceResponseBodyDataTestNetwork {
	s.VerifiedRouteRevision = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetwork) Validate() error {
	if s.AffectedTasks != nil {
		for _, item := range s.AffectedTasks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.ProbeTargets != nil {
		for _, item := range s.ProbeTargets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Switches != nil {
		for _, item := range s.Switches {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetWorkspaceResponseBodyDataTestNetworkAffectedTasks struct {
	// 名称。
	//
	// This parameter is required.
	//
	// example:
	//
	// 登录回归
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// 任务 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// f627f57a-8eda-5120-aa65-a5548a5e21f1
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s GetWorkspaceResponseBodyDataTestNetworkAffectedTasks) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataTestNetworkAffectedTasks) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataTestNetworkAffectedTasks) GetName() *string {
	return s.Name
}

func (s *GetWorkspaceResponseBodyDataTestNetworkAffectedTasks) GetTaskId() *string {
	return s.TaskId
}

func (s *GetWorkspaceResponseBodyDataTestNetworkAffectedTasks) SetName(v string) *GetWorkspaceResponseBodyDataTestNetworkAffectedTasks {
	s.Name = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetworkAffectedTasks) SetTaskId(v string) *GetWorkspaceResponseBodyDataTestNetworkAffectedTasks {
	s.TaskId = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetworkAffectedTasks) Validate() error {
	return dara.Validate(s)
}

type GetWorkspaceResponseBodyDataTestNetworkProbeTargets struct {
	// 地址。
	//
	// This parameter is required.
	//
	// example:
	//
	// app.example.com
	Address *string `json:"Address,omitempty" xml:"Address,omitempty"`
	// 最新尝试。
	LatestAttempt *GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt `json:"LatestAttempt,omitempty" xml:"LatestAttempt,omitempty" type:"Struct"`
	// TCP 探测的目标端口。
	//
	// This parameter is required.
	//
	// example:
	//
	// 443
	Port *int64 `json:"Port,omitempty" xml:"Port,omitempty"`
	// 目标 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// a762c545-b02d-49e1-8ec7-5f820703b030
	TargetId *string `json:"TargetId,omitempty" xml:"TargetId,omitempty"`
}

func (s GetWorkspaceResponseBodyDataTestNetworkProbeTargets) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataTestNetworkProbeTargets) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataTestNetworkProbeTargets) GetAddress() *string {
	return s.Address
}

func (s *GetWorkspaceResponseBodyDataTestNetworkProbeTargets) GetLatestAttempt() *GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt {
	return s.LatestAttempt
}

func (s *GetWorkspaceResponseBodyDataTestNetworkProbeTargets) GetPort() *int64 {
	return s.Port
}

func (s *GetWorkspaceResponseBodyDataTestNetworkProbeTargets) GetTargetId() *string {
	return s.TargetId
}

func (s *GetWorkspaceResponseBodyDataTestNetworkProbeTargets) SetAddress(v string) *GetWorkspaceResponseBodyDataTestNetworkProbeTargets {
	s.Address = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetworkProbeTargets) SetLatestAttempt(v *GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) *GetWorkspaceResponseBodyDataTestNetworkProbeTargets {
	s.LatestAttempt = v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetworkProbeTargets) SetPort(v int64) *GetWorkspaceResponseBodyDataTestNetworkProbeTargets {
	s.Port = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetworkProbeTargets) SetTargetId(v string) *GetWorkspaceResponseBodyDataTestNetworkProbeTargets {
	s.TargetId = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetworkProbeTargets) Validate() error {
	if s.LatestAttempt != nil {
		if err := s.LatestAttempt.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt struct {
	// 代码。
	//
	// example:
	//
	// ResourceNotFound
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// 结束时刻，示例使用 ISO 8601 格式。
	//
	// example:
	//
	// 2026-11-12T00:00:00Z
	FinishedAt *string `json:"FinishedAt,omitempty" xml:"FinishedAt,omitempty"`
	// 是否历史。
	//
	// This parameter is required.
	Historical *bool `json:"Historical,omitempty" xml:"Historical,omitempty"`
	// 操作 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// b192404c-4acf-58b3-97d9-5012b0773661
	OperationId *string `json:"OperationId,omitempty" xml:"OperationId,omitempty"`
	// 开始时刻，示例使用 ISO 8601 格式。
	//
	// This parameter is required.
	//
	// example:
	//
	// 2026-11-11T00:00:00Z
	StartedAt *string `json:"StartedAt,omitempty" xml:"StartedAt,omitempty"`
	// 当前资源或操作的处理状态。
	//
	// This parameter is required.
	//
	// example:
	//
	// RUNNING
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) GetCode() *string {
	return s.Code
}

func (s *GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) GetFinishedAt() *string {
	return s.FinishedAt
}

func (s *GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) GetHistorical() *bool {
	return s.Historical
}

func (s *GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) GetOperationId() *string {
	return s.OperationId
}

func (s *GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) GetStartedAt() *string {
	return s.StartedAt
}

func (s *GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) GetStatus() *string {
	return s.Status
}

func (s *GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) SetCode(v string) *GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt {
	s.Code = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) SetFinishedAt(v string) *GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt {
	s.FinishedAt = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) SetHistorical(v bool) *GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt {
	s.Historical = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) SetOperationId(v string) *GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt {
	s.OperationId = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) SetStartedAt(v string) *GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt {
	s.StartedAt = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) SetStatus(v string) *GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt {
	s.Status = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) Validate() error {
	return dara.Validate(s)
}

type GetWorkspaceResponseBodyDataTestNetworkSwitches struct {
	// 网段。
	//
	// This parameter is required.
	//
	// example:
	//
	// 192.0.2.0/24
	Cidr *string `json:"Cidr,omitempty" xml:"Cidr,omitempty"`
	// 所引用资源的标识，须与引用类型匹配。
	//
	// This parameter is required.
	//
	// example:
	//
	// 124f1851-aa33-5046-9089-7cbf1149338e
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
}

func (s GetWorkspaceResponseBodyDataTestNetworkSwitches) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataTestNetworkSwitches) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataTestNetworkSwitches) GetCidr() *string {
	return s.Cidr
}

func (s *GetWorkspaceResponseBodyDataTestNetworkSwitches) GetId() *string {
	return s.Id
}

func (s *GetWorkspaceResponseBodyDataTestNetworkSwitches) SetCidr(v string) *GetWorkspaceResponseBodyDataTestNetworkSwitches {
	s.Cidr = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetworkSwitches) SetId(v string) *GetWorkspaceResponseBodyDataTestNetworkSwitches {
	s.Id = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataTestNetworkSwitches) Validate() error {
	return dara.Validate(s)
}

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
	// 当前运行环境的准备进度和云端状态。
	Provisioning *GetWorkspaceResponseBodyDataProvisioning `json:"Provisioning,omitempty" xml:"Provisioning,omitempty" type:"Struct"`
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
	// 工作空间运行环境的汇总状态。
	//
	// example:
	//
	// READY
	RuntimeStatus *string `json:"RuntimeStatus,omitempty" xml:"RuntimeStatus,omitempty"`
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

func (s *GetWorkspaceResponseBodyData) GetProvisioning() *GetWorkspaceResponseBodyDataProvisioning {
	return s.Provisioning
}

func (s *GetWorkspaceResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *GetWorkspaceResponseBodyData) GetRevision() *string {
	return s.Revision
}

func (s *GetWorkspaceResponseBodyData) GetRuntimeStatus() *string {
	return s.RuntimeStatus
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

func (s *GetWorkspaceResponseBodyData) SetProvisioning(v *GetWorkspaceResponseBodyDataProvisioning) *GetWorkspaceResponseBodyData {
	s.Provisioning = v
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

func (s *GetWorkspaceResponseBodyData) SetRuntimeStatus(v string) *GetWorkspaceResponseBodyData {
	s.RuntimeStatus = &v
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
	if s.Provisioning != nil {
		if err := s.Provisioning.Validate(); err != nil {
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

type GetWorkspaceResponseBodyDataProvisioning struct {
	// 是否仍有准备步骤在执行或等待执行。
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	Active *bool `json:"Active,omitempty" xml:"Active,omitempty"`
	// 这条准备记录是否已归档。
	//
	// example:
	//
	// false
	Archived *bool `json:"Archived,omitempty" xml:"Archived,omitempty"`
	// VPC 对等连接的准备进度。
	Peering *GetWorkspaceResponseBodyDataProvisioningPeering `json:"Peering,omitempty" xml:"Peering,omitempty" type:"Struct"`
	// 运行环境最近一次核验的结果。
	Runtime *GetWorkspaceResponseBodyDataProvisioningRuntime `json:"Runtime,omitempty" xml:"Runtime,omitempty" type:"Struct"`
	// 本次创建过程的主要步骤。
	//
	// This parameter is required.
	Steps []*GetWorkspaceResponseBodyDataProvisioningSteps `json:"Steps,omitempty" xml:"Steps,omitempty" type:"Repeated"`
}

func (s GetWorkspaceResponseBodyDataProvisioning) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataProvisioning) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataProvisioning) GetActive() *bool {
	return s.Active
}

func (s *GetWorkspaceResponseBodyDataProvisioning) GetArchived() *bool {
	return s.Archived
}

func (s *GetWorkspaceResponseBodyDataProvisioning) GetPeering() *GetWorkspaceResponseBodyDataProvisioningPeering {
	return s.Peering
}

func (s *GetWorkspaceResponseBodyDataProvisioning) GetRuntime() *GetWorkspaceResponseBodyDataProvisioningRuntime {
	return s.Runtime
}

func (s *GetWorkspaceResponseBodyDataProvisioning) GetSteps() []*GetWorkspaceResponseBodyDataProvisioningSteps {
	return s.Steps
}

func (s *GetWorkspaceResponseBodyDataProvisioning) SetActive(v bool) *GetWorkspaceResponseBodyDataProvisioning {
	s.Active = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioning) SetArchived(v bool) *GetWorkspaceResponseBodyDataProvisioning {
	s.Archived = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioning) SetPeering(v *GetWorkspaceResponseBodyDataProvisioningPeering) *GetWorkspaceResponseBodyDataProvisioning {
	s.Peering = v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioning) SetRuntime(v *GetWorkspaceResponseBodyDataProvisioningRuntime) *GetWorkspaceResponseBodyDataProvisioning {
	s.Runtime = v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioning) SetSteps(v []*GetWorkspaceResponseBodyDataProvisioningSteps) *GetWorkspaceResponseBodyDataProvisioning {
	s.Steps = v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioning) Validate() error {
	if s.Peering != nil {
		if err := s.Peering.Validate(); err != nil {
			return err
		}
	}
	if s.Runtime != nil {
		if err := s.Runtime.Validate(); err != nil {
			return err
		}
	}
	if s.Steps != nil {
		for _, item := range s.Steps {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetWorkspaceResponseBodyDataProvisioningPeering struct {
	// 阻塞当前步骤的前置步骤标识。
	//
	// example:
	//
	// VPC
	BlockedBy *string `json:"BlockedBy,omitempty" xml:"BlockedBy,omitempty"`
	// 补充说明当前进度的状态码。
	//
	// example:
	//
	// NAMESPACE_READY
	Detail *string `json:"Detail,omitempty" xml:"Detail,omitempty"`
	// 步骤或子项失败时的诊断信息。
	Issue *GetWorkspaceResponseBodyDataProvisioningPeeringIssue `json:"Issue,omitempty" xml:"Issue,omitempty" type:"Struct"`
	// 该步骤下各个子项的执行进度。
	Items []*GetWorkspaceResponseBodyDataProvisioningPeeringItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// 准备步骤的标识。
	//
	// This parameter is required.
	//
	// example:
	//
	// WORKSPACE
	Kind *string `json:"Kind,omitempty" xml:"Kind,omitempty"`
	// 当前步骤或子项的状态。
	//
	// This parameter is required.
	//
	// example:
	//
	// READY
	State *string `json:"State,omitempty" xml:"State,omitempty"`
	// ATS 是否正在核验该步骤的云端状态。
	//
	// example:
	//
	// true
	Verifying *bool `json:"Verifying,omitempty" xml:"Verifying,omitempty"`
}

func (s GetWorkspaceResponseBodyDataProvisioningPeering) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataProvisioningPeering) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeering) GetBlockedBy() *string {
	return s.BlockedBy
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeering) GetDetail() *string {
	return s.Detail
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeering) GetIssue() *GetWorkspaceResponseBodyDataProvisioningPeeringIssue {
	return s.Issue
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeering) GetItems() []*GetWorkspaceResponseBodyDataProvisioningPeeringItems {
	return s.Items
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeering) GetKind() *string {
	return s.Kind
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeering) GetState() *string {
	return s.State
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeering) GetVerifying() *bool {
	return s.Verifying
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeering) SetBlockedBy(v string) *GetWorkspaceResponseBodyDataProvisioningPeering {
	s.BlockedBy = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeering) SetDetail(v string) *GetWorkspaceResponseBodyDataProvisioningPeering {
	s.Detail = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeering) SetIssue(v *GetWorkspaceResponseBodyDataProvisioningPeeringIssue) *GetWorkspaceResponseBodyDataProvisioningPeering {
	s.Issue = v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeering) SetItems(v []*GetWorkspaceResponseBodyDataProvisioningPeeringItems) *GetWorkspaceResponseBodyDataProvisioningPeering {
	s.Items = v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeering) SetKind(v string) *GetWorkspaceResponseBodyDataProvisioningPeering {
	s.Kind = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeering) SetState(v string) *GetWorkspaceResponseBodyDataProvisioningPeering {
	s.State = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeering) SetVerifying(v bool) *GetWorkspaceResponseBodyDataProvisioningPeering {
	s.Verifying = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeering) Validate() error {
	if s.Issue != nil {
		if err := s.Issue.Validate(); err != nil {
			return err
		}
	}
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetWorkspaceResponseBodyDataProvisioningPeeringIssue struct {
	// 发生错误时执行的操作。
	//
	// example:
	//
	// ALLOCATE_CIDR
	Action *string `json:"Action,omitempty" xml:"Action,omitempty"`
	// 本次操作的诊断错误码。
	//
	// This parameter is required.
	//
	// example:
	//
	// CIDR_CONFLICT
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// 与候选网段重叠的地址段及其来源。
	Conflicts []*GetWorkspaceResponseBodyDataProvisioningPeeringIssueConflicts `json:"Conflicts,omitempty" xml:"Conflicts,omitempty" type:"Repeated"`
	// 用于查询本次故障的诊断编号。
	//
	// This parameter is required.
	//
	// example:
	//
	// 9a8f246e-2767-4c38-bf44-b20b617a51c6
	DiagnosticId *string `json:"DiagnosticId,omitempty" xml:"DiagnosticId,omitempty"`
	// 操作失败的时间。
	//
	// example:
	//
	// 2026-12-01T08:15:00Z
	FailedAt *string `json:"FailedAt,omitempty" xml:"FailedAt,omitempty"`
	// 发生错误的操作子项标识。
	//
	// example:
	//
	// MODEL_CONNECTION
	Item *string `json:"Item,omitempty" xml:"Item,omitempty"`
	// 分配中转网段所需的 IPv4 CIDR 前缀长度。
	//
	// example:
	//
	// 24
	RequiredPrefix *int64 `json:"RequiredPrefix,omitempty" xml:"RequiredPrefix,omitempty"`
}

func (s GetWorkspaceResponseBodyDataProvisioningPeeringIssue) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataProvisioningPeeringIssue) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringIssue) GetAction() *string {
	return s.Action
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringIssue) GetCode() *string {
	return s.Code
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringIssue) GetConflicts() []*GetWorkspaceResponseBodyDataProvisioningPeeringIssueConflicts {
	return s.Conflicts
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringIssue) GetDiagnosticId() *string {
	return s.DiagnosticId
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringIssue) GetFailedAt() *string {
	return s.FailedAt
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringIssue) GetItem() *string {
	return s.Item
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringIssue) GetRequiredPrefix() *int64 {
	return s.RequiredPrefix
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringIssue) SetAction(v string) *GetWorkspaceResponseBodyDataProvisioningPeeringIssue {
	s.Action = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringIssue) SetCode(v string) *GetWorkspaceResponseBodyDataProvisioningPeeringIssue {
	s.Code = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringIssue) SetConflicts(v []*GetWorkspaceResponseBodyDataProvisioningPeeringIssueConflicts) *GetWorkspaceResponseBodyDataProvisioningPeeringIssue {
	s.Conflicts = v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringIssue) SetDiagnosticId(v string) *GetWorkspaceResponseBodyDataProvisioningPeeringIssue {
	s.DiagnosticId = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringIssue) SetFailedAt(v string) *GetWorkspaceResponseBodyDataProvisioningPeeringIssue {
	s.FailedAt = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringIssue) SetItem(v string) *GetWorkspaceResponseBodyDataProvisioningPeeringIssue {
	s.Item = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringIssue) SetRequiredPrefix(v int64) *GetWorkspaceResponseBodyDataProvisioningPeeringIssue {
	s.RequiredPrefix = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringIssue) Validate() error {
	if s.Conflicts != nil {
		for _, item := range s.Conflicts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetWorkspaceResponseBodyDataProvisioningPeeringIssueConflicts struct {
	// 发生重叠的 IPv4 网段。
	//
	// This parameter is required.
	//
	// example:
	//
	// 10.0.0.0/8
	Cidr *string `json:"Cidr,omitempty" xml:"Cidr,omitempty"`
	// 冲突网段的来源：VPC、路由或已占用的地址段。
	//
	// This parameter is required.
	//
	// example:
	//
	// ROUTE
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// 产生该路由的路由表 ID。
	//
	// example:
	//
	// vtb-bp1example00000000001
	TableId *string `json:"TableId,omitempty" xml:"TableId,omitempty"`
}

func (s GetWorkspaceResponseBodyDataProvisioningPeeringIssueConflicts) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataProvisioningPeeringIssueConflicts) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringIssueConflicts) GetCidr() *string {
	return s.Cidr
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringIssueConflicts) GetSource() *string {
	return s.Source
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringIssueConflicts) GetTableId() *string {
	return s.TableId
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringIssueConflicts) SetCidr(v string) *GetWorkspaceResponseBodyDataProvisioningPeeringIssueConflicts {
	s.Cidr = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringIssueConflicts) SetSource(v string) *GetWorkspaceResponseBodyDataProvisioningPeeringIssueConflicts {
	s.Source = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringIssueConflicts) SetTableId(v string) *GetWorkspaceResponseBodyDataProvisioningPeeringIssueConflicts {
	s.TableId = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringIssueConflicts) Validate() error {
	return dara.Validate(s)
}

type GetWorkspaceResponseBodyDataProvisioningPeeringItems struct {
	// 步骤或子项失败时的诊断信息。
	Issue *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue `json:"Issue,omitempty" xml:"Issue,omitempty" type:"Struct"`
	// 执行子项的名称。
	//
	// This parameter is required.
	//
	// example:
	//
	// MODEL_CONNECTION
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// 当前步骤或子项的状态。
	//
	// This parameter is required.
	//
	// example:
	//
	// READY
	State *string `json:"State,omitempty" xml:"State,omitempty"`
}

func (s GetWorkspaceResponseBodyDataProvisioningPeeringItems) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataProvisioningPeeringItems) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItems) GetIssue() *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue {
	return s.Issue
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItems) GetName() *string {
	return s.Name
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItems) GetState() *string {
	return s.State
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItems) SetIssue(v *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue) *GetWorkspaceResponseBodyDataProvisioningPeeringItems {
	s.Issue = v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItems) SetName(v string) *GetWorkspaceResponseBodyDataProvisioningPeeringItems {
	s.Name = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItems) SetState(v string) *GetWorkspaceResponseBodyDataProvisioningPeeringItems {
	s.State = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItems) Validate() error {
	if s.Issue != nil {
		if err := s.Issue.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue struct {
	// 发生错误时执行的操作。
	//
	// example:
	//
	// ALLOCATE_CIDR
	Action *string `json:"Action,omitempty" xml:"Action,omitempty"`
	// 本次操作的诊断错误码。
	//
	// This parameter is required.
	//
	// example:
	//
	// CIDR_CONFLICT
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// 与候选网段重叠的地址段及其来源。
	Conflicts []*GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssueConflicts `json:"Conflicts,omitempty" xml:"Conflicts,omitempty" type:"Repeated"`
	// 用于查询本次故障的诊断编号。
	//
	// This parameter is required.
	//
	// example:
	//
	// 9a8f246e-2767-4c38-bf44-b20b617a51c6
	DiagnosticId *string `json:"DiagnosticId,omitempty" xml:"DiagnosticId,omitempty"`
	// 操作失败的时间。
	//
	// example:
	//
	// 2026-12-01T08:15:00Z
	FailedAt *string `json:"FailedAt,omitempty" xml:"FailedAt,omitempty"`
	// 发生错误的操作子项标识。
	//
	// example:
	//
	// MODEL_CONNECTION
	Item *string `json:"Item,omitempty" xml:"Item,omitempty"`
	// 分配中转网段所需的 IPv4 CIDR 前缀长度。
	//
	// example:
	//
	// 24
	RequiredPrefix *int64 `json:"RequiredPrefix,omitempty" xml:"RequiredPrefix,omitempty"`
}

func (s GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue) GetAction() *string {
	return s.Action
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue) GetCode() *string {
	return s.Code
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue) GetConflicts() []*GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssueConflicts {
	return s.Conflicts
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue) GetDiagnosticId() *string {
	return s.DiagnosticId
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue) GetFailedAt() *string {
	return s.FailedAt
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue) GetItem() *string {
	return s.Item
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue) GetRequiredPrefix() *int64 {
	return s.RequiredPrefix
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue) SetAction(v string) *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue {
	s.Action = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue) SetCode(v string) *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue {
	s.Code = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue) SetConflicts(v []*GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssueConflicts) *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue {
	s.Conflicts = v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue) SetDiagnosticId(v string) *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue {
	s.DiagnosticId = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue) SetFailedAt(v string) *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue {
	s.FailedAt = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue) SetItem(v string) *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue {
	s.Item = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue) SetRequiredPrefix(v int64) *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue {
	s.RequiredPrefix = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssue) Validate() error {
	if s.Conflicts != nil {
		for _, item := range s.Conflicts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssueConflicts struct {
	// 发生重叠的 IPv4 网段。
	//
	// This parameter is required.
	//
	// example:
	//
	// 10.0.0.0/8
	Cidr *string `json:"Cidr,omitempty" xml:"Cidr,omitempty"`
	// 冲突网段的来源：VPC、路由或已占用的地址段。
	//
	// This parameter is required.
	//
	// example:
	//
	// ROUTE
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// 产生该路由的路由表 ID。
	//
	// example:
	//
	// vtb-bp1example00000000001
	TableId *string `json:"TableId,omitempty" xml:"TableId,omitempty"`
}

func (s GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssueConflicts) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssueConflicts) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssueConflicts) GetCidr() *string {
	return s.Cidr
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssueConflicts) GetSource() *string {
	return s.Source
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssueConflicts) GetTableId() *string {
	return s.TableId
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssueConflicts) SetCidr(v string) *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssueConflicts {
	s.Cidr = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssueConflicts) SetSource(v string) *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssueConflicts {
	s.Source = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssueConflicts) SetTableId(v string) *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssueConflicts {
	s.TableId = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningPeeringItemsIssueConflicts) Validate() error {
	return dara.Validate(s)
}

type GetWorkspaceResponseBodyDataProvisioningRuntime struct {
	// 当前是否允许重新准备运行环境。
	//
	// example:
	//
	// true
	CanPrepare *bool `json:"CanPrepare,omitempty" xml:"CanPrepare,omitempty"`
	// 最后一次确认云端运行环境状态的时间。
	//
	// example:
	//
	// 2026-12-01T08:15:00Z
	ConfirmedAt *string `json:"ConfirmedAt,omitempty" xml:"ConfirmedAt,omitempty"`
	// 用于查询本次故障的诊断编号。
	//
	// example:
	//
	// 9a8f246e-2767-4c38-bf44-b20b617a51c6
	DiagnosticId *string `json:"DiagnosticId,omitempty" xml:"DiagnosticId,omitempty"`
	// 运行环境操作的错误码。
	//
	// example:
	//
	// NETWORK_DISABLED
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// 失败的运行环境操作 ID。
	//
	// example:
	//
	// 9a8f246e-2767-4c38-bf44-b20b617a51c6
	FailedOperationId *string `json:"FailedOperationId,omitempty" xml:"FailedOperationId,omitempty"`
	// 运行环境的代次。
	//
	// example:
	//
	// 1
	Generation *int64 `json:"Generation,omitempty" xml:"Generation,omitempty"`
	// 最近一次记录的云端状态。
	//
	// example:
	//
	// Initialized
	LastStatus *string `json:"LastStatus,omitempty" xml:"LastStatus,omitempty"`
	// 当前公网工作空间的沙箱公网出口 IPv4，可用于配置被测服务的访问白名单。仅在当前运行环境的地址可核验时返回，重建后需核对地址。
	//
	// example:
	//
	// 203.0.113.24
	PublicEgressIp *string `json:"PublicEgressIp,omitempty" xml:"PublicEgressIp,omitempty"`
	// 当前步骤或子项的状态。
	//
	// This parameter is required.
	//
	// example:
	//
	// READY
	State *string `json:"State,omitempty" xml:"State,omitempty"`
}

func (s GetWorkspaceResponseBodyDataProvisioningRuntime) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataProvisioningRuntime) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataProvisioningRuntime) GetCanPrepare() *bool {
	return s.CanPrepare
}

func (s *GetWorkspaceResponseBodyDataProvisioningRuntime) GetConfirmedAt() *string {
	return s.ConfirmedAt
}

func (s *GetWorkspaceResponseBodyDataProvisioningRuntime) GetDiagnosticId() *string {
	return s.DiagnosticId
}

func (s *GetWorkspaceResponseBodyDataProvisioningRuntime) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetWorkspaceResponseBodyDataProvisioningRuntime) GetFailedOperationId() *string {
	return s.FailedOperationId
}

func (s *GetWorkspaceResponseBodyDataProvisioningRuntime) GetGeneration() *int64 {
	return s.Generation
}

func (s *GetWorkspaceResponseBodyDataProvisioningRuntime) GetLastStatus() *string {
	return s.LastStatus
}

func (s *GetWorkspaceResponseBodyDataProvisioningRuntime) GetPublicEgressIp() *string {
	return s.PublicEgressIp
}

func (s *GetWorkspaceResponseBodyDataProvisioningRuntime) GetState() *string {
	return s.State
}

func (s *GetWorkspaceResponseBodyDataProvisioningRuntime) SetCanPrepare(v bool) *GetWorkspaceResponseBodyDataProvisioningRuntime {
	s.CanPrepare = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningRuntime) SetConfirmedAt(v string) *GetWorkspaceResponseBodyDataProvisioningRuntime {
	s.ConfirmedAt = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningRuntime) SetDiagnosticId(v string) *GetWorkspaceResponseBodyDataProvisioningRuntime {
	s.DiagnosticId = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningRuntime) SetErrorCode(v string) *GetWorkspaceResponseBodyDataProvisioningRuntime {
	s.ErrorCode = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningRuntime) SetFailedOperationId(v string) *GetWorkspaceResponseBodyDataProvisioningRuntime {
	s.FailedOperationId = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningRuntime) SetGeneration(v int64) *GetWorkspaceResponseBodyDataProvisioningRuntime {
	s.Generation = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningRuntime) SetLastStatus(v string) *GetWorkspaceResponseBodyDataProvisioningRuntime {
	s.LastStatus = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningRuntime) SetPublicEgressIp(v string) *GetWorkspaceResponseBodyDataProvisioningRuntime {
	s.PublicEgressIp = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningRuntime) SetState(v string) *GetWorkspaceResponseBodyDataProvisioningRuntime {
	s.State = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningRuntime) Validate() error {
	return dara.Validate(s)
}

type GetWorkspaceResponseBodyDataProvisioningSteps struct {
	// 阻塞当前步骤的前置步骤标识。
	//
	// example:
	//
	// VPC
	BlockedBy *string `json:"BlockedBy,omitempty" xml:"BlockedBy,omitempty"`
	// 补充说明当前进度的状态码。
	//
	// example:
	//
	// NAMESPACE_READY
	Detail *string `json:"Detail,omitempty" xml:"Detail,omitempty"`
	// 步骤或子项失败时的诊断信息。
	Issue *GetWorkspaceResponseBodyDataProvisioningStepsIssue `json:"Issue,omitempty" xml:"Issue,omitempty" type:"Struct"`
	// 该步骤下各个子项的执行进度。
	Items []*GetWorkspaceResponseBodyDataProvisioningStepsItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// 准备步骤的标识。
	//
	// This parameter is required.
	//
	// example:
	//
	// WORKSPACE
	Kind *string `json:"Kind,omitempty" xml:"Kind,omitempty"`
	// 当前步骤或子项的状态。
	//
	// This parameter is required.
	//
	// example:
	//
	// READY
	State *string `json:"State,omitempty" xml:"State,omitempty"`
	// ATS 是否正在核验该步骤的云端状态。
	//
	// example:
	//
	// true
	Verifying *bool `json:"Verifying,omitempty" xml:"Verifying,omitempty"`
}

func (s GetWorkspaceResponseBodyDataProvisioningSteps) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataProvisioningSteps) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataProvisioningSteps) GetBlockedBy() *string {
	return s.BlockedBy
}

func (s *GetWorkspaceResponseBodyDataProvisioningSteps) GetDetail() *string {
	return s.Detail
}

func (s *GetWorkspaceResponseBodyDataProvisioningSteps) GetIssue() *GetWorkspaceResponseBodyDataProvisioningStepsIssue {
	return s.Issue
}

func (s *GetWorkspaceResponseBodyDataProvisioningSteps) GetItems() []*GetWorkspaceResponseBodyDataProvisioningStepsItems {
	return s.Items
}

func (s *GetWorkspaceResponseBodyDataProvisioningSteps) GetKind() *string {
	return s.Kind
}

func (s *GetWorkspaceResponseBodyDataProvisioningSteps) GetState() *string {
	return s.State
}

func (s *GetWorkspaceResponseBodyDataProvisioningSteps) GetVerifying() *bool {
	return s.Verifying
}

func (s *GetWorkspaceResponseBodyDataProvisioningSteps) SetBlockedBy(v string) *GetWorkspaceResponseBodyDataProvisioningSteps {
	s.BlockedBy = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningSteps) SetDetail(v string) *GetWorkspaceResponseBodyDataProvisioningSteps {
	s.Detail = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningSteps) SetIssue(v *GetWorkspaceResponseBodyDataProvisioningStepsIssue) *GetWorkspaceResponseBodyDataProvisioningSteps {
	s.Issue = v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningSteps) SetItems(v []*GetWorkspaceResponseBodyDataProvisioningStepsItems) *GetWorkspaceResponseBodyDataProvisioningSteps {
	s.Items = v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningSteps) SetKind(v string) *GetWorkspaceResponseBodyDataProvisioningSteps {
	s.Kind = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningSteps) SetState(v string) *GetWorkspaceResponseBodyDataProvisioningSteps {
	s.State = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningSteps) SetVerifying(v bool) *GetWorkspaceResponseBodyDataProvisioningSteps {
	s.Verifying = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningSteps) Validate() error {
	if s.Issue != nil {
		if err := s.Issue.Validate(); err != nil {
			return err
		}
	}
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetWorkspaceResponseBodyDataProvisioningStepsIssue struct {
	// 发生错误时执行的操作。
	//
	// example:
	//
	// ALLOCATE_CIDR
	Action *string `json:"Action,omitempty" xml:"Action,omitempty"`
	// 本次操作的诊断错误码。
	//
	// This parameter is required.
	//
	// example:
	//
	// CIDR_CONFLICT
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// 与候选网段重叠的地址段及其来源。
	Conflicts []*GetWorkspaceResponseBodyDataProvisioningStepsIssueConflicts `json:"Conflicts,omitempty" xml:"Conflicts,omitempty" type:"Repeated"`
	// 用于查询本次故障的诊断编号。
	//
	// This parameter is required.
	//
	// example:
	//
	// 9a8f246e-2767-4c38-bf44-b20b617a51c6
	DiagnosticId *string `json:"DiagnosticId,omitempty" xml:"DiagnosticId,omitempty"`
	// 操作失败的时间。
	//
	// example:
	//
	// 2026-12-01T08:15:00Z
	FailedAt *string `json:"FailedAt,omitempty" xml:"FailedAt,omitempty"`
	// 发生错误的操作子项标识。
	//
	// example:
	//
	// MODEL_CONNECTION
	Item *string `json:"Item,omitempty" xml:"Item,omitempty"`
	// 分配中转网段所需的 IPv4 CIDR 前缀长度。
	//
	// example:
	//
	// 24
	RequiredPrefix *int64 `json:"RequiredPrefix,omitempty" xml:"RequiredPrefix,omitempty"`
}

func (s GetWorkspaceResponseBodyDataProvisioningStepsIssue) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataProvisioningStepsIssue) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsIssue) GetAction() *string {
	return s.Action
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsIssue) GetCode() *string {
	return s.Code
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsIssue) GetConflicts() []*GetWorkspaceResponseBodyDataProvisioningStepsIssueConflicts {
	return s.Conflicts
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsIssue) GetDiagnosticId() *string {
	return s.DiagnosticId
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsIssue) GetFailedAt() *string {
	return s.FailedAt
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsIssue) GetItem() *string {
	return s.Item
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsIssue) GetRequiredPrefix() *int64 {
	return s.RequiredPrefix
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsIssue) SetAction(v string) *GetWorkspaceResponseBodyDataProvisioningStepsIssue {
	s.Action = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsIssue) SetCode(v string) *GetWorkspaceResponseBodyDataProvisioningStepsIssue {
	s.Code = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsIssue) SetConflicts(v []*GetWorkspaceResponseBodyDataProvisioningStepsIssueConflicts) *GetWorkspaceResponseBodyDataProvisioningStepsIssue {
	s.Conflicts = v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsIssue) SetDiagnosticId(v string) *GetWorkspaceResponseBodyDataProvisioningStepsIssue {
	s.DiagnosticId = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsIssue) SetFailedAt(v string) *GetWorkspaceResponseBodyDataProvisioningStepsIssue {
	s.FailedAt = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsIssue) SetItem(v string) *GetWorkspaceResponseBodyDataProvisioningStepsIssue {
	s.Item = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsIssue) SetRequiredPrefix(v int64) *GetWorkspaceResponseBodyDataProvisioningStepsIssue {
	s.RequiredPrefix = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsIssue) Validate() error {
	if s.Conflicts != nil {
		for _, item := range s.Conflicts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetWorkspaceResponseBodyDataProvisioningStepsIssueConflicts struct {
	// 发生重叠的 IPv4 网段。
	//
	// This parameter is required.
	//
	// example:
	//
	// 10.0.0.0/8
	Cidr *string `json:"Cidr,omitempty" xml:"Cidr,omitempty"`
	// 冲突网段的来源：VPC、路由或已占用的地址段。
	//
	// This parameter is required.
	//
	// example:
	//
	// ROUTE
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// 产生该路由的路由表 ID。
	//
	// example:
	//
	// vtb-bp1example00000000001
	TableId *string `json:"TableId,omitempty" xml:"TableId,omitempty"`
}

func (s GetWorkspaceResponseBodyDataProvisioningStepsIssueConflicts) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataProvisioningStepsIssueConflicts) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsIssueConflicts) GetCidr() *string {
	return s.Cidr
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsIssueConflicts) GetSource() *string {
	return s.Source
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsIssueConflicts) GetTableId() *string {
	return s.TableId
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsIssueConflicts) SetCidr(v string) *GetWorkspaceResponseBodyDataProvisioningStepsIssueConflicts {
	s.Cidr = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsIssueConflicts) SetSource(v string) *GetWorkspaceResponseBodyDataProvisioningStepsIssueConflicts {
	s.Source = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsIssueConflicts) SetTableId(v string) *GetWorkspaceResponseBodyDataProvisioningStepsIssueConflicts {
	s.TableId = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsIssueConflicts) Validate() error {
	return dara.Validate(s)
}

type GetWorkspaceResponseBodyDataProvisioningStepsItems struct {
	// 步骤或子项失败时的诊断信息。
	Issue *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue `json:"Issue,omitempty" xml:"Issue,omitempty" type:"Struct"`
	// 执行子项的名称。
	//
	// This parameter is required.
	//
	// example:
	//
	// MODEL_CONNECTION
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// 当前步骤或子项的状态。
	//
	// This parameter is required.
	//
	// example:
	//
	// READY
	State *string `json:"State,omitempty" xml:"State,omitempty"`
}

func (s GetWorkspaceResponseBodyDataProvisioningStepsItems) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataProvisioningStepsItems) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItems) GetIssue() *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue {
	return s.Issue
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItems) GetName() *string {
	return s.Name
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItems) GetState() *string {
	return s.State
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItems) SetIssue(v *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue) *GetWorkspaceResponseBodyDataProvisioningStepsItems {
	s.Issue = v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItems) SetName(v string) *GetWorkspaceResponseBodyDataProvisioningStepsItems {
	s.Name = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItems) SetState(v string) *GetWorkspaceResponseBodyDataProvisioningStepsItems {
	s.State = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItems) Validate() error {
	if s.Issue != nil {
		if err := s.Issue.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue struct {
	// 发生错误时执行的操作。
	//
	// example:
	//
	// ALLOCATE_CIDR
	Action *string `json:"Action,omitempty" xml:"Action,omitempty"`
	// 本次操作的诊断错误码。
	//
	// This parameter is required.
	//
	// example:
	//
	// CIDR_CONFLICT
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// 与候选网段重叠的地址段及其来源。
	Conflicts []*GetWorkspaceResponseBodyDataProvisioningStepsItemsIssueConflicts `json:"Conflicts,omitempty" xml:"Conflicts,omitempty" type:"Repeated"`
	// 用于查询本次故障的诊断编号。
	//
	// This parameter is required.
	//
	// example:
	//
	// 9a8f246e-2767-4c38-bf44-b20b617a51c6
	DiagnosticId *string `json:"DiagnosticId,omitempty" xml:"DiagnosticId,omitempty"`
	// 操作失败的时间。
	//
	// example:
	//
	// 2026-12-01T08:15:00Z
	FailedAt *string `json:"FailedAt,omitempty" xml:"FailedAt,omitempty"`
	// 发生错误的操作子项标识。
	//
	// example:
	//
	// MODEL_CONNECTION
	Item *string `json:"Item,omitempty" xml:"Item,omitempty"`
	// 分配中转网段所需的 IPv4 CIDR 前缀长度。
	//
	// example:
	//
	// 24
	RequiredPrefix *int64 `json:"RequiredPrefix,omitempty" xml:"RequiredPrefix,omitempty"`
}

func (s GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue) GetAction() *string {
	return s.Action
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue) GetCode() *string {
	return s.Code
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue) GetConflicts() []*GetWorkspaceResponseBodyDataProvisioningStepsItemsIssueConflicts {
	return s.Conflicts
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue) GetDiagnosticId() *string {
	return s.DiagnosticId
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue) GetFailedAt() *string {
	return s.FailedAt
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue) GetItem() *string {
	return s.Item
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue) GetRequiredPrefix() *int64 {
	return s.RequiredPrefix
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue) SetAction(v string) *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue {
	s.Action = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue) SetCode(v string) *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue {
	s.Code = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue) SetConflicts(v []*GetWorkspaceResponseBodyDataProvisioningStepsItemsIssueConflicts) *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue {
	s.Conflicts = v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue) SetDiagnosticId(v string) *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue {
	s.DiagnosticId = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue) SetFailedAt(v string) *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue {
	s.FailedAt = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue) SetItem(v string) *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue {
	s.Item = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue) SetRequiredPrefix(v int64) *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue {
	s.RequiredPrefix = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssue) Validate() error {
	if s.Conflicts != nil {
		for _, item := range s.Conflicts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetWorkspaceResponseBodyDataProvisioningStepsItemsIssueConflicts struct {
	// 发生重叠的 IPv4 网段。
	//
	// This parameter is required.
	//
	// example:
	//
	// 10.0.0.0/8
	Cidr *string `json:"Cidr,omitempty" xml:"Cidr,omitempty"`
	// 冲突网段的来源：VPC、路由或已占用的地址段。
	//
	// This parameter is required.
	//
	// example:
	//
	// ROUTE
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// 产生该路由的路由表 ID。
	//
	// example:
	//
	// vtb-bp1example00000000001
	TableId *string `json:"TableId,omitempty" xml:"TableId,omitempty"`
}

func (s GetWorkspaceResponseBodyDataProvisioningStepsItemsIssueConflicts) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceResponseBodyDataProvisioningStepsItemsIssueConflicts) GoString() string {
	return s.String()
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssueConflicts) GetCidr() *string {
	return s.Cidr
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssueConflicts) GetSource() *string {
	return s.Source
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssueConflicts) GetTableId() *string {
	return s.TableId
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssueConflicts) SetCidr(v string) *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssueConflicts {
	s.Cidr = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssueConflicts) SetSource(v string) *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssueConflicts {
	s.Source = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssueConflicts) SetTableId(v string) *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssueConflicts {
	s.TableId = &v
	return s
}

func (s *GetWorkspaceResponseBodyDataProvisioningStepsItemsIssueConflicts) Validate() error {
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

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWorkspaceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *CreateWorkspaceResponseBodyData) *CreateWorkspaceResponseBody
	GetData() *CreateWorkspaceResponseBodyData
	SetRequestId(v string) *CreateWorkspaceResponseBody
	GetRequestId() *string
}

type CreateWorkspaceResponseBody struct {
	// 本次操作返回的业务数据，字段含义见下级参数。
	//
	// This parameter is required.
	Data *CreateWorkspaceResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 请求的唯一标识，可用于定位本次调用。
	//
	// This parameter is required.
	//
	// example:
	//
	// 072a44b4-39bf-52c5-8427-55e9e2636c18
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateWorkspaceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkspaceResponseBody) GoString() string {
	return s.String()
}

func (s *CreateWorkspaceResponseBody) GetData() *CreateWorkspaceResponseBodyData {
	return s.Data
}

func (s *CreateWorkspaceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateWorkspaceResponseBody) SetData(v *CreateWorkspaceResponseBodyData) *CreateWorkspaceResponseBody {
	s.Data = v
	return s
}

func (s *CreateWorkspaceResponseBody) SetRequestId(v string) *CreateWorkspaceResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateWorkspaceResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateWorkspaceResponseBodyData struct {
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
	// 名称。
	//
	// This parameter is required.
	//
	// example:
	//
	// 登录回归
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// 地域 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// 工作空间运行环境的汇总状态。
	//
	// example:
	//
	// READY
	RuntimeStatus *string `json:"RuntimeStatus,omitempty" xml:"RuntimeStatus,omitempty"`
	// 测试网络。
	TestNetwork *CreateWorkspaceResponseBodyDataTestNetwork `json:"TestNetwork,omitempty" xml:"TestNetwork,omitempty" type:"Struct"`
	// 工作空间 ID。使用目标工作空间的标识，可从 ListWorkspaces 的返回结果获取。
	//
	// This parameter is required.
	//
	// example:
	//
	// de608ced-5ecb-5e84-bb6a-ce3147af80f9
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s CreateWorkspaceResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkspaceResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateWorkspaceResponseBodyData) GetCustomerVpcId() *string {
	return s.CustomerVpcId
}

func (s *CreateWorkspaceResponseBodyData) GetCustomerVpcRegion() *string {
	return s.CustomerVpcRegion
}

func (s *CreateWorkspaceResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *CreateWorkspaceResponseBodyData) GetName() *string {
	return s.Name
}

func (s *CreateWorkspaceResponseBodyData) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateWorkspaceResponseBodyData) GetRuntimeStatus() *string {
	return s.RuntimeStatus
}

func (s *CreateWorkspaceResponseBodyData) GetTestNetwork() *CreateWorkspaceResponseBodyDataTestNetwork {
	return s.TestNetwork
}

func (s *CreateWorkspaceResponseBodyData) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *CreateWorkspaceResponseBodyData) SetCustomerVpcId(v string) *CreateWorkspaceResponseBodyData {
	s.CustomerVpcId = &v
	return s
}

func (s *CreateWorkspaceResponseBodyData) SetCustomerVpcRegion(v string) *CreateWorkspaceResponseBodyData {
	s.CustomerVpcRegion = &v
	return s
}

func (s *CreateWorkspaceResponseBodyData) SetDescription(v string) *CreateWorkspaceResponseBodyData {
	s.Description = &v
	return s
}

func (s *CreateWorkspaceResponseBodyData) SetName(v string) *CreateWorkspaceResponseBodyData {
	s.Name = &v
	return s
}

func (s *CreateWorkspaceResponseBodyData) SetRegionId(v string) *CreateWorkspaceResponseBodyData {
	s.RegionId = &v
	return s
}

func (s *CreateWorkspaceResponseBodyData) SetRuntimeStatus(v string) *CreateWorkspaceResponseBodyData {
	s.RuntimeStatus = &v
	return s
}

func (s *CreateWorkspaceResponseBodyData) SetTestNetwork(v *CreateWorkspaceResponseBodyDataTestNetwork) *CreateWorkspaceResponseBodyData {
	s.TestNetwork = v
	return s
}

func (s *CreateWorkspaceResponseBodyData) SetWorkspaceId(v string) *CreateWorkspaceResponseBodyData {
	s.WorkspaceId = &v
	return s
}

func (s *CreateWorkspaceResponseBodyData) Validate() error {
	if s.TestNetwork != nil {
		if err := s.TestNetwork.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateWorkspaceResponseBodyDataTestNetwork struct {
	// 受影响的任务列表。
	AffectedTasks []*CreateWorkspaceResponseBodyDataTestNetworkAffectedTasks `json:"AffectedTasks,omitempty" xml:"AffectedTasks,omitempty" type:"Repeated"`
	// 模式。
	//
	// This parameter is required.
	//
	// example:
	//
	// SELECTED
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// 探测目标列表。
	ProbeTargets []*CreateWorkspaceResponseBodyDataTestNetworkProbeTargets `json:"ProbeTargets,omitempty" xml:"ProbeTargets,omitempty" type:"Repeated"`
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
	Switches []*CreateWorkspaceResponseBodyDataTestNetworkSwitches `json:"Switches,omitempty" xml:"Switches,omitempty" type:"Repeated"`
	// 已验证路由修订版本。
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	VerifiedRouteRevision *int64 `json:"VerifiedRouteRevision,omitempty" xml:"VerifiedRouteRevision,omitempty"`
}

func (s CreateWorkspaceResponseBodyDataTestNetwork) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkspaceResponseBodyDataTestNetwork) GoString() string {
	return s.String()
}

func (s *CreateWorkspaceResponseBodyDataTestNetwork) GetAffectedTasks() []*CreateWorkspaceResponseBodyDataTestNetworkAffectedTasks {
	return s.AffectedTasks
}

func (s *CreateWorkspaceResponseBodyDataTestNetwork) GetMode() *string {
	return s.Mode
}

func (s *CreateWorkspaceResponseBodyDataTestNetwork) GetProbeTargets() []*CreateWorkspaceResponseBodyDataTestNetworkProbeTargets {
	return s.ProbeTargets
}

func (s *CreateWorkspaceResponseBodyDataTestNetwork) GetReadySwitchIds() []*string {
	return s.ReadySwitchIds
}

func (s *CreateWorkspaceResponseBodyDataTestNetwork) GetRevision() *int64 {
	return s.Revision
}

func (s *CreateWorkspaceResponseBodyDataTestNetwork) GetRouteError() *string {
	return s.RouteError
}

func (s *CreateWorkspaceResponseBodyDataTestNetwork) GetRouteRevision() *int64 {
	return s.RouteRevision
}

func (s *CreateWorkspaceResponseBodyDataTestNetwork) GetRouteState() *string {
	return s.RouteState
}

func (s *CreateWorkspaceResponseBodyDataTestNetwork) GetSecurityGroupIds() []*string {
	return s.SecurityGroupIds
}

func (s *CreateWorkspaceResponseBodyDataTestNetwork) GetSwitches() []*CreateWorkspaceResponseBodyDataTestNetworkSwitches {
	return s.Switches
}

func (s *CreateWorkspaceResponseBodyDataTestNetwork) GetVerifiedRouteRevision() *int64 {
	return s.VerifiedRouteRevision
}

func (s *CreateWorkspaceResponseBodyDataTestNetwork) SetAffectedTasks(v []*CreateWorkspaceResponseBodyDataTestNetworkAffectedTasks) *CreateWorkspaceResponseBodyDataTestNetwork {
	s.AffectedTasks = v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetwork) SetMode(v string) *CreateWorkspaceResponseBodyDataTestNetwork {
	s.Mode = &v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetwork) SetProbeTargets(v []*CreateWorkspaceResponseBodyDataTestNetworkProbeTargets) *CreateWorkspaceResponseBodyDataTestNetwork {
	s.ProbeTargets = v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetwork) SetReadySwitchIds(v []*string) *CreateWorkspaceResponseBodyDataTestNetwork {
	s.ReadySwitchIds = v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetwork) SetRevision(v int64) *CreateWorkspaceResponseBodyDataTestNetwork {
	s.Revision = &v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetwork) SetRouteError(v string) *CreateWorkspaceResponseBodyDataTestNetwork {
	s.RouteError = &v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetwork) SetRouteRevision(v int64) *CreateWorkspaceResponseBodyDataTestNetwork {
	s.RouteRevision = &v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetwork) SetRouteState(v string) *CreateWorkspaceResponseBodyDataTestNetwork {
	s.RouteState = &v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetwork) SetSecurityGroupIds(v []*string) *CreateWorkspaceResponseBodyDataTestNetwork {
	s.SecurityGroupIds = v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetwork) SetSwitches(v []*CreateWorkspaceResponseBodyDataTestNetworkSwitches) *CreateWorkspaceResponseBodyDataTestNetwork {
	s.Switches = v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetwork) SetVerifiedRouteRevision(v int64) *CreateWorkspaceResponseBodyDataTestNetwork {
	s.VerifiedRouteRevision = &v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetwork) Validate() error {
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

type CreateWorkspaceResponseBodyDataTestNetworkAffectedTasks struct {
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

func (s CreateWorkspaceResponseBodyDataTestNetworkAffectedTasks) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkspaceResponseBodyDataTestNetworkAffectedTasks) GoString() string {
	return s.String()
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkAffectedTasks) GetName() *string {
	return s.Name
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkAffectedTasks) GetTaskId() *string {
	return s.TaskId
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkAffectedTasks) SetName(v string) *CreateWorkspaceResponseBodyDataTestNetworkAffectedTasks {
	s.Name = &v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkAffectedTasks) SetTaskId(v string) *CreateWorkspaceResponseBodyDataTestNetworkAffectedTasks {
	s.TaskId = &v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkAffectedTasks) Validate() error {
	return dara.Validate(s)
}

type CreateWorkspaceResponseBodyDataTestNetworkProbeTargets struct {
	// 地址。
	//
	// This parameter is required.
	//
	// example:
	//
	// app.example.com
	Address *string `json:"Address,omitempty" xml:"Address,omitempty"`
	// 最新尝试。
	LatestAttempt *CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt `json:"LatestAttempt,omitempty" xml:"LatestAttempt,omitempty" type:"Struct"`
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

func (s CreateWorkspaceResponseBodyDataTestNetworkProbeTargets) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkspaceResponseBodyDataTestNetworkProbeTargets) GoString() string {
	return s.String()
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkProbeTargets) GetAddress() *string {
	return s.Address
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkProbeTargets) GetLatestAttempt() *CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt {
	return s.LatestAttempt
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkProbeTargets) GetPort() *int64 {
	return s.Port
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkProbeTargets) GetTargetId() *string {
	return s.TargetId
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkProbeTargets) SetAddress(v string) *CreateWorkspaceResponseBodyDataTestNetworkProbeTargets {
	s.Address = &v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkProbeTargets) SetLatestAttempt(v *CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) *CreateWorkspaceResponseBodyDataTestNetworkProbeTargets {
	s.LatestAttempt = v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkProbeTargets) SetPort(v int64) *CreateWorkspaceResponseBodyDataTestNetworkProbeTargets {
	s.Port = &v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkProbeTargets) SetTargetId(v string) *CreateWorkspaceResponseBodyDataTestNetworkProbeTargets {
	s.TargetId = &v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkProbeTargets) Validate() error {
	if s.LatestAttempt != nil {
		if err := s.LatestAttempt.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt struct {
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

func (s CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) GoString() string {
	return s.String()
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) GetCode() *string {
	return s.Code
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) GetFinishedAt() *string {
	return s.FinishedAt
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) GetHistorical() *bool {
	return s.Historical
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) GetOperationId() *string {
	return s.OperationId
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) GetStartedAt() *string {
	return s.StartedAt
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) GetStatus() *string {
	return s.Status
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) SetCode(v string) *CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt {
	s.Code = &v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) SetFinishedAt(v string) *CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt {
	s.FinishedAt = &v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) SetHistorical(v bool) *CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt {
	s.Historical = &v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) SetOperationId(v string) *CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt {
	s.OperationId = &v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) SetStartedAt(v string) *CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt {
	s.StartedAt = &v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) SetStatus(v string) *CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt {
	s.Status = &v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkProbeTargetsLatestAttempt) Validate() error {
	return dara.Validate(s)
}

type CreateWorkspaceResponseBodyDataTestNetworkSwitches struct {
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

func (s CreateWorkspaceResponseBodyDataTestNetworkSwitches) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkspaceResponseBodyDataTestNetworkSwitches) GoString() string {
	return s.String()
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkSwitches) GetCidr() *string {
	return s.Cidr
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkSwitches) GetId() *string {
	return s.Id
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkSwitches) SetCidr(v string) *CreateWorkspaceResponseBodyDataTestNetworkSwitches {
	s.Cidr = &v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkSwitches) SetId(v string) *CreateWorkspaceResponseBodyDataTestNetworkSwitches {
	s.Id = &v
	return s
}

func (s *CreateWorkspaceResponseBodyDataTestNetworkSwitches) Validate() error {
	return dara.Validate(s)
}

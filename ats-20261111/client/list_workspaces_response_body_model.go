// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListWorkspacesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListWorkspacesResponseBodyData) *ListWorkspacesResponseBody
	GetData() *ListWorkspacesResponseBodyData
	SetRequestId(v string) *ListWorkspacesResponseBody
	GetRequestId() *string
}

type ListWorkspacesResponseBody struct {
	// 本次操作返回的业务数据，字段含义见下级参数。
	//
	// This parameter is required.
	Data *ListWorkspacesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// 请求的唯一标识，可用于定位本次调用。
	//
	// This parameter is required.
	//
	// example:
	//
	// 072a44b4-39bf-52c5-8427-55e9e2636c18
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListWorkspacesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspacesResponseBody) GoString() string {
	return s.String()
}

func (s *ListWorkspacesResponseBody) GetData() *ListWorkspacesResponseBodyData {
	return s.Data
}

func (s *ListWorkspacesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListWorkspacesResponseBody) SetData(v *ListWorkspacesResponseBodyData) *ListWorkspacesResponseBody {
	s.Data = v
	return s
}

func (s *ListWorkspacesResponseBody) SetRequestId(v string) *ListWorkspacesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListWorkspacesResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListWorkspacesResponseBodyData struct {
	// 是否还有下一页。为 true 时使用返回的 NextToken 继续查询。
	//
	// This parameter is required.
	HasMore *bool `json:"HasMore,omitempty" xml:"HasMore,omitempty"`
	// 本页查询返回的记录列表。
	//
	// This parameter is required.
	Items []*ListWorkspacesResponseBodyDataItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// 单页最多返回的记录数。
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// 分页令牌。继续查询时沿用上一页返回的值，并保持筛选条件一致。
	//
	// example:
	//
	// eyJwYWdlIjoyfQ
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
}

func (s ListWorkspacesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspacesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListWorkspacesResponseBodyData) GetHasMore() *bool {
	return s.HasMore
}

func (s *ListWorkspacesResponseBodyData) GetItems() []*ListWorkspacesResponseBodyDataItems {
	return s.Items
}

func (s *ListWorkspacesResponseBodyData) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListWorkspacesResponseBodyData) GetNextToken() *string {
	return s.NextToken
}

func (s *ListWorkspacesResponseBodyData) SetHasMore(v bool) *ListWorkspacesResponseBodyData {
	s.HasMore = &v
	return s
}

func (s *ListWorkspacesResponseBodyData) SetItems(v []*ListWorkspacesResponseBodyDataItems) *ListWorkspacesResponseBodyData {
	s.Items = v
	return s
}

func (s *ListWorkspacesResponseBodyData) SetMaxResults(v int32) *ListWorkspacesResponseBodyData {
	s.MaxResults = &v
	return s
}

func (s *ListWorkspacesResponseBodyData) SetNextToken(v string) *ListWorkspacesResponseBodyData {
	s.NextToken = &v
	return s
}

func (s *ListWorkspacesResponseBodyData) Validate() error {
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

type ListWorkspacesResponseBodyDataItems struct {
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
	TestNetwork *ListWorkspacesResponseBodyDataItemsTestNetwork `json:"TestNetwork,omitempty" xml:"TestNetwork,omitempty" type:"Struct"`
	// 工作空间的唯一标识，可用于查询该空间下的测试资源。
	//
	// This parameter is required.
	//
	// example:
	//
	// de608ced-5ecb-5e84-bb6a-ce3147af80f9
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s ListWorkspacesResponseBodyDataItems) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspacesResponseBodyDataItems) GoString() string {
	return s.String()
}

func (s *ListWorkspacesResponseBodyDataItems) GetCustomerVpcId() *string {
	return s.CustomerVpcId
}

func (s *ListWorkspacesResponseBodyDataItems) GetCustomerVpcRegion() *string {
	return s.CustomerVpcRegion
}

func (s *ListWorkspacesResponseBodyDataItems) GetDescription() *string {
	return s.Description
}

func (s *ListWorkspacesResponseBodyDataItems) GetName() *string {
	return s.Name
}

func (s *ListWorkspacesResponseBodyDataItems) GetRegionId() *string {
	return s.RegionId
}

func (s *ListWorkspacesResponseBodyDataItems) GetRuntimeStatus() *string {
	return s.RuntimeStatus
}

func (s *ListWorkspacesResponseBodyDataItems) GetTestNetwork() *ListWorkspacesResponseBodyDataItemsTestNetwork {
	return s.TestNetwork
}

func (s *ListWorkspacesResponseBodyDataItems) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *ListWorkspacesResponseBodyDataItems) SetCustomerVpcId(v string) *ListWorkspacesResponseBodyDataItems {
	s.CustomerVpcId = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItems) SetCustomerVpcRegion(v string) *ListWorkspacesResponseBodyDataItems {
	s.CustomerVpcRegion = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItems) SetDescription(v string) *ListWorkspacesResponseBodyDataItems {
	s.Description = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItems) SetName(v string) *ListWorkspacesResponseBodyDataItems {
	s.Name = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItems) SetRegionId(v string) *ListWorkspacesResponseBodyDataItems {
	s.RegionId = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItems) SetRuntimeStatus(v string) *ListWorkspacesResponseBodyDataItems {
	s.RuntimeStatus = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItems) SetTestNetwork(v *ListWorkspacesResponseBodyDataItemsTestNetwork) *ListWorkspacesResponseBodyDataItems {
	s.TestNetwork = v
	return s
}

func (s *ListWorkspacesResponseBodyDataItems) SetWorkspaceId(v string) *ListWorkspacesResponseBodyDataItems {
	s.WorkspaceId = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItems) Validate() error {
	if s.TestNetwork != nil {
		if err := s.TestNetwork.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListWorkspacesResponseBodyDataItemsTestNetwork struct {
	// 受影响的任务列表。
	AffectedTasks []*ListWorkspacesResponseBodyDataItemsTestNetworkAffectedTasks `json:"AffectedTasks,omitempty" xml:"AffectedTasks,omitempty" type:"Repeated"`
	// 模式。
	//
	// This parameter is required.
	//
	// example:
	//
	// SELECTED
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// 探测目标列表。
	ProbeTargets []*ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargets `json:"ProbeTargets,omitempty" xml:"ProbeTargets,omitempty" type:"Repeated"`
	// 就绪交换机 ID 列表。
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
	Switches []*ListWorkspacesResponseBodyDataItemsTestNetworkSwitches `json:"Switches,omitempty" xml:"Switches,omitempty" type:"Repeated"`
	// 已验证路由修订版本。
	//
	// example:
	//
	// 1
	VerifiedRouteRevision *int64 `json:"VerifiedRouteRevision,omitempty" xml:"VerifiedRouteRevision,omitempty"`
}

func (s ListWorkspacesResponseBodyDataItemsTestNetwork) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspacesResponseBodyDataItemsTestNetwork) GoString() string {
	return s.String()
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetwork) GetAffectedTasks() []*ListWorkspacesResponseBodyDataItemsTestNetworkAffectedTasks {
	return s.AffectedTasks
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetwork) GetMode() *string {
	return s.Mode
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetwork) GetProbeTargets() []*ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargets {
	return s.ProbeTargets
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetwork) GetReadySwitchIds() []*string {
	return s.ReadySwitchIds
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetwork) GetRevision() *int64 {
	return s.Revision
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetwork) GetRouteError() *string {
	return s.RouteError
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetwork) GetRouteRevision() *int64 {
	return s.RouteRevision
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetwork) GetRouteState() *string {
	return s.RouteState
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetwork) GetSecurityGroupIds() []*string {
	return s.SecurityGroupIds
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetwork) GetSwitches() []*ListWorkspacesResponseBodyDataItemsTestNetworkSwitches {
	return s.Switches
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetwork) GetVerifiedRouteRevision() *int64 {
	return s.VerifiedRouteRevision
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetwork) SetAffectedTasks(v []*ListWorkspacesResponseBodyDataItemsTestNetworkAffectedTasks) *ListWorkspacesResponseBodyDataItemsTestNetwork {
	s.AffectedTasks = v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetwork) SetMode(v string) *ListWorkspacesResponseBodyDataItemsTestNetwork {
	s.Mode = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetwork) SetProbeTargets(v []*ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargets) *ListWorkspacesResponseBodyDataItemsTestNetwork {
	s.ProbeTargets = v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetwork) SetReadySwitchIds(v []*string) *ListWorkspacesResponseBodyDataItemsTestNetwork {
	s.ReadySwitchIds = v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetwork) SetRevision(v int64) *ListWorkspacesResponseBodyDataItemsTestNetwork {
	s.Revision = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetwork) SetRouteError(v string) *ListWorkspacesResponseBodyDataItemsTestNetwork {
	s.RouteError = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetwork) SetRouteRevision(v int64) *ListWorkspacesResponseBodyDataItemsTestNetwork {
	s.RouteRevision = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetwork) SetRouteState(v string) *ListWorkspacesResponseBodyDataItemsTestNetwork {
	s.RouteState = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetwork) SetSecurityGroupIds(v []*string) *ListWorkspacesResponseBodyDataItemsTestNetwork {
	s.SecurityGroupIds = v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetwork) SetSwitches(v []*ListWorkspacesResponseBodyDataItemsTestNetworkSwitches) *ListWorkspacesResponseBodyDataItemsTestNetwork {
	s.Switches = v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetwork) SetVerifiedRouteRevision(v int64) *ListWorkspacesResponseBodyDataItemsTestNetwork {
	s.VerifiedRouteRevision = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetwork) Validate() error {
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

type ListWorkspacesResponseBodyDataItemsTestNetworkAffectedTasks struct {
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

func (s ListWorkspacesResponseBodyDataItemsTestNetworkAffectedTasks) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspacesResponseBodyDataItemsTestNetworkAffectedTasks) GoString() string {
	return s.String()
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkAffectedTasks) GetName() *string {
	return s.Name
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkAffectedTasks) GetTaskId() *string {
	return s.TaskId
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkAffectedTasks) SetName(v string) *ListWorkspacesResponseBodyDataItemsTestNetworkAffectedTasks {
	s.Name = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkAffectedTasks) SetTaskId(v string) *ListWorkspacesResponseBodyDataItemsTestNetworkAffectedTasks {
	s.TaskId = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkAffectedTasks) Validate() error {
	return dara.Validate(s)
}

type ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargets struct {
	// 探测目标的地址。
	//
	// This parameter is required.
	//
	// example:
	//
	// 10.0.1.23
	Address *string `json:"Address,omitempty" xml:"Address,omitempty"`
	// 最新尝试。
	LatestAttempt *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt `json:"LatestAttempt,omitempty" xml:"LatestAttempt,omitempty" type:"Struct"`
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

func (s ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargets) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargets) GoString() string {
	return s.String()
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargets) GetAddress() *string {
	return s.Address
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargets) GetLatestAttempt() *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt {
	return s.LatestAttempt
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargets) GetPort() *int64 {
	return s.Port
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargets) GetTargetId() *string {
	return s.TargetId
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargets) SetAddress(v string) *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargets {
	s.Address = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargets) SetLatestAttempt(v *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt) *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargets {
	s.LatestAttempt = v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargets) SetPort(v int64) *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargets {
	s.Port = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargets) SetTargetId(v string) *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargets {
	s.TargetId = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargets) Validate() error {
	if s.LatestAttempt != nil {
		if err := s.LatestAttempt.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt struct {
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

func (s ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt) GoString() string {
	return s.String()
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt) GetCode() *string {
	return s.Code
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt) GetFinishedAt() *string {
	return s.FinishedAt
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt) GetHistorical() *bool {
	return s.Historical
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt) GetOperationId() *string {
	return s.OperationId
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt) GetStartedAt() *string {
	return s.StartedAt
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt) GetStatus() *string {
	return s.Status
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt) SetCode(v string) *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt {
	s.Code = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt) SetFinishedAt(v string) *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt {
	s.FinishedAt = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt) SetHistorical(v bool) *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt {
	s.Historical = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt) SetOperationId(v string) *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt {
	s.OperationId = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt) SetStartedAt(v string) *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt {
	s.StartedAt = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt) SetStatus(v string) *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt {
	s.Status = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkProbeTargetsLatestAttempt) Validate() error {
	return dara.Validate(s)
}

type ListWorkspacesResponseBodyDataItemsTestNetworkSwitches struct {
	// 网段。
	//
	// This parameter is required.
	//
	// example:
	//
	// 192.0.2.0/24
	Cidr *string `json:"Cidr,omitempty" xml:"Cidr,omitempty"`
	// 交换机 ID。
	//
	// This parameter is required.
	//
	// example:
	//
	// vsw-bp1example00000000001
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
}

func (s ListWorkspacesResponseBodyDataItemsTestNetworkSwitches) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspacesResponseBodyDataItemsTestNetworkSwitches) GoString() string {
	return s.String()
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkSwitches) GetCidr() *string {
	return s.Cidr
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkSwitches) GetId() *string {
	return s.Id
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkSwitches) SetCidr(v string) *ListWorkspacesResponseBodyDataItemsTestNetworkSwitches {
	s.Cidr = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkSwitches) SetId(v string) *ListWorkspacesResponseBodyDataItemsTestNetworkSwitches {
	s.Id = &v
	return s
}

func (s *ListWorkspacesResponseBodyDataItemsTestNetworkSwitches) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDBResourceGroupShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *ModifyDBResourceGroupShrinkRequest
	GetClientToken() *string
	SetClusterMode(v string) *ModifyDBResourceGroupShrinkRequest
	GetClusterMode() *string
	SetClusterSizeResource(v string) *ModifyDBResourceGroupShrinkRequest
	GetClusterSizeResource() *string
	SetDBClusterId(v string) *ModifyDBResourceGroupShrinkRequest
	GetDBClusterId() *string
	SetEngineParamsShrink(v string) *ModifyDBResourceGroupShrinkRequest
	GetEngineParamsShrink() *string
	SetGroupName(v string) *ModifyDBResourceGroupShrinkRequest
	GetGroupName() *string
	SetGroupType(v string) *ModifyDBResourceGroupShrinkRequest
	GetGroupType() *string
	SetMaxClusterCount(v int32) *ModifyDBResourceGroupShrinkRequest
	GetMaxClusterCount() *int32
	SetMaxComputeResource(v string) *ModifyDBResourceGroupShrinkRequest
	GetMaxComputeResource() *string
	SetMinClusterCount(v int32) *ModifyDBResourceGroupShrinkRequest
	GetMinClusterCount() *int32
	SetMinComputeResource(v string) *ModifyDBResourceGroupShrinkRequest
	GetMinComputeResource() *string
	SetNodeNum(v int32) *ModifyDBResourceGroupShrinkRequest
	GetNodeNum() *int32
	SetOwnerAccount(v string) *ModifyDBResourceGroupShrinkRequest
	GetOwnerAccount() *string
	SetOwnerId(v int64) *ModifyDBResourceGroupShrinkRequest
	GetOwnerId() *int64
	SetPoolUserListShrink(v string) *ModifyDBResourceGroupShrinkRequest
	GetPoolUserListShrink() *string
	SetResourceOwnerAccount(v string) *ModifyDBResourceGroupShrinkRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *ModifyDBResourceGroupShrinkRequest
	GetResourceOwnerId() *int64
}

type ModifyDBResourceGroupShrinkRequest struct {
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the value, and you must ensure that the value is unique among different requests. The value is case-sensitive and can be up to 64 ASCII characters in length.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-t7241****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The resource group mode. Valid values:
	//
	// - **Disable*	- (default): Regular mode.
	//
	// - **AutoScale**: Auto scaling mode.
	//
	// example:
	//
	// AutoScale
	ClusterMode *string `json:"ClusterMode,omitempty" xml:"ClusterMode,omitempty"`
	// The resource specification of a single cluster, in ACUs.
	//
	// example:
	//
	// 16ACU
	ClusterSizeResource *string `json:"ClusterSizeResource,omitempty" xml:"ClusterSizeResource,omitempty"`
	// The cluster ID.
	//
	// > You can call the [DescribeDBClusters](https://help.aliyun.com/document_detail/129857.html) operation to query the IDs of all Data Warehouse Edition clusters in the specified region.
	//
	// This parameter is required.
	//
	// example:
	//
	// am-bp1ub9grke1****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The configuration parameters for Spark applications, which apply to all Spark jobs executed in this resource group. To configure parameters for a specific Spark job, you can set them in the code when submitting the job.
	//
	// example:
	//
	// {"spark.adb.version":"3.5"}
	EngineParamsShrink *string `json:"EngineParams,omitempty" xml:"EngineParams,omitempty"`
	// The name of the resource group.
	//
	// This parameter is required.
	//
	// example:
	//
	// test_group
	GroupName *string `json:"GroupName,omitempty" xml:"GroupName,omitempty"`
	// The query type. Valid values:
	//
	// - **interactive*	- (default): Interactive query mode.
	//
	// - **batch**: Batch query mode.
	//
	// - **Job**: Offline query mode.
	//
	// > For more information, see [Query execution modes](https://help.aliyun.com/document_detail/189502.html).
	//
	// example:
	//
	// batch
	GroupType *string `json:"GroupType,omitempty" xml:"GroupType,omitempty"`
	// The maximum number of clusters that can run in the resource group. The maximum value is 10.
	//
	// example:
	//
	// 4
	MaxClusterCount *int32 `json:"MaxClusterCount,omitempty" xml:"MaxClusterCount,omitempty"`
	// The maximum reserved computing resources.
	//
	// - If the resource group type is Interactive, the maximum reserved computing resources are the currently unallocated resources of the cluster, and the step size is 16 ACUs.
	//
	// - If the resource group type is Job, the maximum reserved computing resources are the currently unallocated resources of the cluster, and the step size is 8 ACUs.
	//
	// example:
	//
	// 48ACU
	MaxComputeResource *string `json:"MaxComputeResource,omitempty" xml:"MaxComputeResource,omitempty"`
	// The minimum number of clusters that must run in the resource group. The minimum value is 1.
	//
	// example:
	//
	// 1
	MinClusterCount *int32 `json:"MinClusterCount,omitempty" xml:"MinClusterCount,omitempty"`
	// The minimum reserved computing resources.
	//
	// - If the resource group type is Interactive, the minimum reserved computing resources are 16 ACUs.
	//
	// - If the resource group type is Job, the minimum reserved computing resources are 0 ACUs.
	//
	// example:
	//
	// 0ACU
	MinComputeResource *string `json:"MinComputeResource,omitempty" xml:"MinComputeResource,omitempty"`
	// The number of nodes. Default value: 0.
	//
	// - The resources of one node are 16 cores and 64 GB.
	//
	// - The number of nodes cannot be too large. The total resources of the nodes (number of nodes × 16 cores and 64 GB per node) must be less than or equal to the remaining available resources of the cluster.
	//
	// example:
	//
	// 1
	NodeNum      *int32  `json:"NodeNum,omitempty" xml:"NodeNum,omitempty"`
	OwnerAccount *string `json:"OwnerAccount,omitempty" xml:"OwnerAccount,omitempty"`
	OwnerId      *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	// The list of database accounts to bind. You can bind both regular and privileged database accounts.
	PoolUserListShrink   *string `json:"PoolUserList,omitempty" xml:"PoolUserList,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
}

func (s ModifyDBResourceGroupShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyDBResourceGroupShrinkRequest) GoString() string {
	return s.String()
}

func (s *ModifyDBResourceGroupShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ModifyDBResourceGroupShrinkRequest) GetClusterMode() *string {
	return s.ClusterMode
}

func (s *ModifyDBResourceGroupShrinkRequest) GetClusterSizeResource() *string {
	return s.ClusterSizeResource
}

func (s *ModifyDBResourceGroupShrinkRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *ModifyDBResourceGroupShrinkRequest) GetEngineParamsShrink() *string {
	return s.EngineParamsShrink
}

func (s *ModifyDBResourceGroupShrinkRequest) GetGroupName() *string {
	return s.GroupName
}

func (s *ModifyDBResourceGroupShrinkRequest) GetGroupType() *string {
	return s.GroupType
}

func (s *ModifyDBResourceGroupShrinkRequest) GetMaxClusterCount() *int32 {
	return s.MaxClusterCount
}

func (s *ModifyDBResourceGroupShrinkRequest) GetMaxComputeResource() *string {
	return s.MaxComputeResource
}

func (s *ModifyDBResourceGroupShrinkRequest) GetMinClusterCount() *int32 {
	return s.MinClusterCount
}

func (s *ModifyDBResourceGroupShrinkRequest) GetMinComputeResource() *string {
	return s.MinComputeResource
}

func (s *ModifyDBResourceGroupShrinkRequest) GetNodeNum() *int32 {
	return s.NodeNum
}

func (s *ModifyDBResourceGroupShrinkRequest) GetOwnerAccount() *string {
	return s.OwnerAccount
}

func (s *ModifyDBResourceGroupShrinkRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *ModifyDBResourceGroupShrinkRequest) GetPoolUserListShrink() *string {
	return s.PoolUserListShrink
}

func (s *ModifyDBResourceGroupShrinkRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *ModifyDBResourceGroupShrinkRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *ModifyDBResourceGroupShrinkRequest) SetClientToken(v string) *ModifyDBResourceGroupShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *ModifyDBResourceGroupShrinkRequest) SetClusterMode(v string) *ModifyDBResourceGroupShrinkRequest {
	s.ClusterMode = &v
	return s
}

func (s *ModifyDBResourceGroupShrinkRequest) SetClusterSizeResource(v string) *ModifyDBResourceGroupShrinkRequest {
	s.ClusterSizeResource = &v
	return s
}

func (s *ModifyDBResourceGroupShrinkRequest) SetDBClusterId(v string) *ModifyDBResourceGroupShrinkRequest {
	s.DBClusterId = &v
	return s
}

func (s *ModifyDBResourceGroupShrinkRequest) SetEngineParamsShrink(v string) *ModifyDBResourceGroupShrinkRequest {
	s.EngineParamsShrink = &v
	return s
}

func (s *ModifyDBResourceGroupShrinkRequest) SetGroupName(v string) *ModifyDBResourceGroupShrinkRequest {
	s.GroupName = &v
	return s
}

func (s *ModifyDBResourceGroupShrinkRequest) SetGroupType(v string) *ModifyDBResourceGroupShrinkRequest {
	s.GroupType = &v
	return s
}

func (s *ModifyDBResourceGroupShrinkRequest) SetMaxClusterCount(v int32) *ModifyDBResourceGroupShrinkRequest {
	s.MaxClusterCount = &v
	return s
}

func (s *ModifyDBResourceGroupShrinkRequest) SetMaxComputeResource(v string) *ModifyDBResourceGroupShrinkRequest {
	s.MaxComputeResource = &v
	return s
}

func (s *ModifyDBResourceGroupShrinkRequest) SetMinClusterCount(v int32) *ModifyDBResourceGroupShrinkRequest {
	s.MinClusterCount = &v
	return s
}

func (s *ModifyDBResourceGroupShrinkRequest) SetMinComputeResource(v string) *ModifyDBResourceGroupShrinkRequest {
	s.MinComputeResource = &v
	return s
}

func (s *ModifyDBResourceGroupShrinkRequest) SetNodeNum(v int32) *ModifyDBResourceGroupShrinkRequest {
	s.NodeNum = &v
	return s
}

func (s *ModifyDBResourceGroupShrinkRequest) SetOwnerAccount(v string) *ModifyDBResourceGroupShrinkRequest {
	s.OwnerAccount = &v
	return s
}

func (s *ModifyDBResourceGroupShrinkRequest) SetOwnerId(v int64) *ModifyDBResourceGroupShrinkRequest {
	s.OwnerId = &v
	return s
}

func (s *ModifyDBResourceGroupShrinkRequest) SetPoolUserListShrink(v string) *ModifyDBResourceGroupShrinkRequest {
	s.PoolUserListShrink = &v
	return s
}

func (s *ModifyDBResourceGroupShrinkRequest) SetResourceOwnerAccount(v string) *ModifyDBResourceGroupShrinkRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *ModifyDBResourceGroupShrinkRequest) SetResourceOwnerId(v int64) *ModifyDBResourceGroupShrinkRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *ModifyDBResourceGroupShrinkRequest) Validate() error {
	return dara.Validate(s)
}

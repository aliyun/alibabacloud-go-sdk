// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWorkspaceQueueRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *CreateWorkspaceQueueRequest
	GetDescription() *string
	SetGpuSpec(v []*string) *CreateWorkspaceQueueRequest
	GetGpuSpec() []*string
	SetInstanceId(v string) *CreateWorkspaceQueueRequest
	GetInstanceId() *string
	SetPaymentType(v string) *CreateWorkspaceQueueRequest
	GetPaymentType() *string
	SetPreheat(v bool) *CreateWorkspaceQueueRequest
	GetPreheat() *bool
	SetQueueCategory(v string) *CreateWorkspaceQueueRequest
	GetQueueCategory() *string
	SetResourceSpec(v *CreateWorkspaceQueueRequestResourceSpec) *CreateWorkspaceQueueRequest
	GetResourceSpec() *CreateWorkspaceQueueRequestResourceSpec
	SetWorkspaceId(v string) *CreateWorkspaceQueueRequest
	GetWorkspaceId() *string
	SetWorkspaceQueueName(v string) *CreateWorkspaceQueueRequest
	GetWorkspaceQueueName() *string
	SetRegionId(v string) *CreateWorkspaceQueueRequest
	GetRegionId() *string
}

type CreateWorkspaceQueueRequest struct {
	// The description.
	//
	// example:
	//
	// Ray Cluster for dev.
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The list of GPU instance types.
	//
	// example:
	//
	// ["ecs.gn7i-c16g1.4xlarge"]
	GpuSpec []*string `json:"gpuSpec,omitempty" xml:"gpuSpec,omitempty" type:"Repeated"`
	// The Ray cluster instance ID.
	//
	// example:
	//
	// ray-k7nm8ahl5te4tg91-ey7blpbg
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The billing method of the instance. Valid values:
	//
	// - PayAsYouGo: pay-as-you-go
	//
	// - Pre: subscription
	//
	// example:
	//
	// PayAsYouGo
	PaymentType *string `json:"paymentType,omitempty" xml:"paymentType,omitempty"`
	// Specifies whether resource prefetch is enabled.
	//
	// example:
	//
	// false
	Preheat *bool `json:"preheat,omitempty" xml:"preheat,omitempty"`
	// The type of the queue, such as CPU or GPU.
	//
	// example:
	//
	// CPU
	QueueCategory *string `json:"queueCategory,omitempty" xml:"queueCategory,omitempty"`
	// The resource specifications.
	//
	// example:
	//
	// {"cu":20,"maxCu":50,"exclusive":true,"minCu":10}
	ResourceSpec *CreateWorkspaceQueueRequestResourceSpec `json:"resourceSpec,omitempty" xml:"resourceSpec,omitempty" type:"Struct"`
	// The workspace ID.
	//
	// example:
	//
	// w-975bcfda9625****
	WorkspaceId *string `json:"workspaceId,omitempty" xml:"workspaceId,omitempty"`
	// The name of the workspace queue.
	//
	// example:
	//
	// dev_queue
	WorkspaceQueueName *string `json:"workspaceQueueName,omitempty" xml:"workspaceQueueName,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
}

func (s CreateWorkspaceQueueRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkspaceQueueRequest) GoString() string {
	return s.String()
}

func (s *CreateWorkspaceQueueRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateWorkspaceQueueRequest) GetGpuSpec() []*string {
	return s.GpuSpec
}

func (s *CreateWorkspaceQueueRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateWorkspaceQueueRequest) GetPaymentType() *string {
	return s.PaymentType
}

func (s *CreateWorkspaceQueueRequest) GetPreheat() *bool {
	return s.Preheat
}

func (s *CreateWorkspaceQueueRequest) GetQueueCategory() *string {
	return s.QueueCategory
}

func (s *CreateWorkspaceQueueRequest) GetResourceSpec() *CreateWorkspaceQueueRequestResourceSpec {
	return s.ResourceSpec
}

func (s *CreateWorkspaceQueueRequest) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *CreateWorkspaceQueueRequest) GetWorkspaceQueueName() *string {
	return s.WorkspaceQueueName
}

func (s *CreateWorkspaceQueueRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *CreateWorkspaceQueueRequest) SetDescription(v string) *CreateWorkspaceQueueRequest {
	s.Description = &v
	return s
}

func (s *CreateWorkspaceQueueRequest) SetGpuSpec(v []*string) *CreateWorkspaceQueueRequest {
	s.GpuSpec = v
	return s
}

func (s *CreateWorkspaceQueueRequest) SetInstanceId(v string) *CreateWorkspaceQueueRequest {
	s.InstanceId = &v
	return s
}

func (s *CreateWorkspaceQueueRequest) SetPaymentType(v string) *CreateWorkspaceQueueRequest {
	s.PaymentType = &v
	return s
}

func (s *CreateWorkspaceQueueRequest) SetPreheat(v bool) *CreateWorkspaceQueueRequest {
	s.Preheat = &v
	return s
}

func (s *CreateWorkspaceQueueRequest) SetQueueCategory(v string) *CreateWorkspaceQueueRequest {
	s.QueueCategory = &v
	return s
}

func (s *CreateWorkspaceQueueRequest) SetResourceSpec(v *CreateWorkspaceQueueRequestResourceSpec) *CreateWorkspaceQueueRequest {
	s.ResourceSpec = v
	return s
}

func (s *CreateWorkspaceQueueRequest) SetWorkspaceId(v string) *CreateWorkspaceQueueRequest {
	s.WorkspaceId = &v
	return s
}

func (s *CreateWorkspaceQueueRequest) SetWorkspaceQueueName(v string) *CreateWorkspaceQueueRequest {
	s.WorkspaceQueueName = &v
	return s
}

func (s *CreateWorkspaceQueueRequest) SetRegionId(v string) *CreateWorkspaceQueueRequest {
	s.RegionId = &v
	return s
}

func (s *CreateWorkspaceQueueRequest) Validate() error {
	if s.ResourceSpec != nil {
		if err := s.ResourceSpec.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateWorkspaceQueueRequestResourceSpec struct {
	// The upper limit of workspace resources.
	//
	// example:
	//
	// 1000
	Cu *int64 `json:"cu,omitempty" xml:"cu,omitempty"`
	// Specifies whether the CPU sub-queue is declared as exclusive. If set to true, the queue reserves minCu CUs (requires 1 ≤ minCu ≤ cu/maxCu; missing or out-of-bounds values are rejected by the backend with a 400 error), and the corresponding quota is deducted from the minimum quota of the workspace root quota. If set to false or not specified, the minimum quota of the queue is always 0, which is consistent with the historical semantics since version 1.23.0. Only CPU sub-queues participate in this semantics: parent_queue and GPU queues ignore this field, and the minCu value passed for non-exclusive queues is treated as 0. This value is stored in the database as user intent (workspace_queue.exclusive), and the actual reserved capacity is carried by minResource.cpu. The exclusivity flag delivered to the scheduling side is only allowed on the workspace root quota. It is derived by the backend based on whether there is a direct CPU sub-queue declared as exclusive, and is not delivered along with sub-queues.
	//
	// example:
	//
	// true
	Exclusive *bool `json:"exclusive,omitempty" xml:"exclusive,omitempty"`
	// The number of GPUs.
	//
	// example:
	//
	// 100
	Gpu *int32 `json:"gpu,omitempty" xml:"gpu,omitempty"`
	// The number of GPU machines. This parameter is valid only for subscription instances.
	//
	// example:
	//
	// 8
	GpuMachineNum *int32 `json:"gpuMachineNum,omitempty" xml:"gpuMachineNum,omitempty"`
	// The maximum number of CUs.
	//
	// example:
	//
	// 4
	MaxCu *int64 `json:"maxCu,omitempty" xml:"maxCu,omitempty"`
	// The reserved capacity (minimum CUs) for an exclusive queue. The cu and maxCu parameters still represent the upper limit. This parameter is valid only when exclusive is set to true, and must meet the condition 1 ≤ minCu ≤ cu/maxCu. If exclusive is not set to true, this value is ignored and treated as 0. The minimum quota for non-exclusive queues is always 0.
	//
	// example:
	//
	// 10
	MinCu *int32 `json:"minCu,omitempty" xml:"minCu,omitempty"`
}

func (s CreateWorkspaceQueueRequestResourceSpec) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkspaceQueueRequestResourceSpec) GoString() string {
	return s.String()
}

func (s *CreateWorkspaceQueueRequestResourceSpec) GetCu() *int64 {
	return s.Cu
}

func (s *CreateWorkspaceQueueRequestResourceSpec) GetExclusive() *bool {
	return s.Exclusive
}

func (s *CreateWorkspaceQueueRequestResourceSpec) GetGpu() *int32 {
	return s.Gpu
}

func (s *CreateWorkspaceQueueRequestResourceSpec) GetGpuMachineNum() *int32 {
	return s.GpuMachineNum
}

func (s *CreateWorkspaceQueueRequestResourceSpec) GetMaxCu() *int64 {
	return s.MaxCu
}

func (s *CreateWorkspaceQueueRequestResourceSpec) GetMinCu() *int32 {
	return s.MinCu
}

func (s *CreateWorkspaceQueueRequestResourceSpec) SetCu(v int64) *CreateWorkspaceQueueRequestResourceSpec {
	s.Cu = &v
	return s
}

func (s *CreateWorkspaceQueueRequestResourceSpec) SetExclusive(v bool) *CreateWorkspaceQueueRequestResourceSpec {
	s.Exclusive = &v
	return s
}

func (s *CreateWorkspaceQueueRequestResourceSpec) SetGpu(v int32) *CreateWorkspaceQueueRequestResourceSpec {
	s.Gpu = &v
	return s
}

func (s *CreateWorkspaceQueueRequestResourceSpec) SetGpuMachineNum(v int32) *CreateWorkspaceQueueRequestResourceSpec {
	s.GpuMachineNum = &v
	return s
}

func (s *CreateWorkspaceQueueRequestResourceSpec) SetMaxCu(v int64) *CreateWorkspaceQueueRequestResourceSpec {
	s.MaxCu = &v
	return s
}

func (s *CreateWorkspaceQueueRequestResourceSpec) SetMinCu(v int32) *CreateWorkspaceQueueRequestResourceSpec {
	s.MinCu = &v
	return s
}

func (s *CreateWorkspaceQueueRequestResourceSpec) Validate() error {
	return dara.Validate(s)
}

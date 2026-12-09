// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEditWorkspaceQueueRequest interface {
  dara.Model
  String() string
  GoString() string
  SetDescription(v string) *EditWorkspaceQueueRequest
  GetDescription() *string 
  SetEnvironments(v []*string) *EditWorkspaceQueueRequest
  GetEnvironments() []*string 
  SetGpuSpec(v []*string) *EditWorkspaceQueueRequest
  GetGpuSpec() []*string 
  SetInstanceId(v string) *EditWorkspaceQueueRequest
  GetInstanceId() *string 
  SetResourceSpec(v *EditWorkspaceQueueRequestResourceSpec) *EditWorkspaceQueueRequest
  GetResourceSpec() *EditWorkspaceQueueRequestResourceSpec 
  SetWorkspaceId(v string) *EditWorkspaceQueueRequest
  GetWorkspaceId() *string 
  SetWorkspaceQueueName(v string) *EditWorkspaceQueueRequest
  GetWorkspaceQueueName() *string 
  SetRegionId(v string) *EditWorkspaceQueueRequest
  GetRegionId() *string 
}

type EditWorkspaceQueueRequest struct {
  // The description.
  // 
  // example:
  // 
  // test queue
  Description *string `json:"description,omitempty" xml:"description,omitempty"`
  // The queue environment types.
  // 
  // example:
  // 
  // ["dev"]
  Environments []*string `json:"environments,omitempty" xml:"environments,omitempty" type:"Repeated"`
  // The list of GPU models.
  // 
  // example:
  // 
  // ["ecs.gn7i-c16g1.4xlarge"]
  GpuSpec []*string `json:"gpuSpec,omitempty" xml:"gpuSpec,omitempty" type:"Repeated"`
  // The ID of the subscription GPU quota instance.
  // 
  // example:
  // 
  // i-bp1gpuexample****
  InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
  // The resource specifications.
  // 
  // example:
  // 
  // {"cu":20,"maxCu":50,"exclusive":true,"minCu":10}
  ResourceSpec *EditWorkspaceQueueRequestResourceSpec `json:"resourceSpec,omitempty" xml:"resourceSpec,omitempty" type:"Struct"`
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

func (s EditWorkspaceQueueRequest) String() string {
  return dara.Prettify(s)
}

func (s EditWorkspaceQueueRequest) GoString() string {
  return s.String()
}

func (s *EditWorkspaceQueueRequest) GetDescription() *string  {
  return s.Description
}

func (s *EditWorkspaceQueueRequest) GetEnvironments() []*string  {
  return s.Environments
}

func (s *EditWorkspaceQueueRequest) GetGpuSpec() []*string  {
  return s.GpuSpec
}

func (s *EditWorkspaceQueueRequest) GetInstanceId() *string  {
  return s.InstanceId
}

func (s *EditWorkspaceQueueRequest) GetResourceSpec() *EditWorkspaceQueueRequestResourceSpec  {
  return s.ResourceSpec
}

func (s *EditWorkspaceQueueRequest) GetWorkspaceId() *string  {
  return s.WorkspaceId
}

func (s *EditWorkspaceQueueRequest) GetWorkspaceQueueName() *string  {
  return s.WorkspaceQueueName
}

func (s *EditWorkspaceQueueRequest) GetRegionId() *string  {
  return s.RegionId
}

func (s *EditWorkspaceQueueRequest) SetDescription(v string) *EditWorkspaceQueueRequest {
  s.Description = &v
  return s
}

func (s *EditWorkspaceQueueRequest) SetEnvironments(v []*string) *EditWorkspaceQueueRequest {
  s.Environments = v
  return s
}

func (s *EditWorkspaceQueueRequest) SetGpuSpec(v []*string) *EditWorkspaceQueueRequest {
  s.GpuSpec = v
  return s
}

func (s *EditWorkspaceQueueRequest) SetInstanceId(v string) *EditWorkspaceQueueRequest {
  s.InstanceId = &v
  return s
}

func (s *EditWorkspaceQueueRequest) SetResourceSpec(v *EditWorkspaceQueueRequestResourceSpec) *EditWorkspaceQueueRequest {
  s.ResourceSpec = v
  return s
}

func (s *EditWorkspaceQueueRequest) SetWorkspaceId(v string) *EditWorkspaceQueueRequest {
  s.WorkspaceId = &v
  return s
}

func (s *EditWorkspaceQueueRequest) SetWorkspaceQueueName(v string) *EditWorkspaceQueueRequest {
  s.WorkspaceQueueName = &v
  return s
}

func (s *EditWorkspaceQueueRequest) SetRegionId(v string) *EditWorkspaceQueueRequest {
  s.RegionId = &v
  return s
}

func (s *EditWorkspaceQueueRequest) Validate() error {
  if s.ResourceSpec != nil {
    if err := s.ResourceSpec.Validate(); err != nil {
      return err
    }
  }
  return nil
}

type EditWorkspaceQueueRequestResourceSpec struct {
  // The upper limit of resources for the workspace queue.
  // 
  // example:
  // 
  // 1000
  Cu *int64 `json:"cu,omitempty" xml:"cu,omitempty"`
  // Specifies whether the CPU subqueue is declared as exclusive. If set to true, the queue reserves minCu CUs (requires 1 ≤ minCu ≤ cu or maxCu; missing or out-of-bounds values are rejected by the backend with a 400 error), and the corresponding quota is deducted from the minimum quota of the workspace root. If set to false or not provided, the minimum quota of the queue is always 0, which is consistent with the historical semantics since version 1.23.0. Only CPU subqueues participate in this semantics: parent_queue and GPU queues ignore this field, and the minCu value passed for non-exclusive queues is treated as 0. This value is stored in the database as user intent (workspace_queue.exclusive), and the actual reserved amount is carried by minResource.cpu. The exclusive flag delivered to the scheduling side is only allowed to appear on the workspace root quota. It is derived by the backend based on whether there are direct CPU subqueues declared as exclusive, and is not delivered along with the subqueues.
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
  // The number of GPU machines.
  // 
  // example:
  // 
  // 2
  GpuMachineNum *int32 `json:"gpuMachineNum,omitempty" xml:"gpuMachineNum,omitempty"`
  // The maximum number of CUs.
  // 
  // example:
  // 
  // 2
  MaxCu *int64 `json:"maxCu,omitempty" xml:"maxCu,omitempty"`
  // The reserved amount (minimum CUs) for an exclusive queue. The cu and maxCu parameters still represent the upper limit. This parameter is valid only when exclusive is set to true, and must meet the condition 1 ≤ minCu ≤ cu or maxCu. If exclusive is not set to true, this value is ignored and treated as 0. The minimum quota for non-exclusive queues is always 0.
  // 
  // example:
  // 
  // 10
  MinCu *int32 `json:"minCu,omitempty" xml:"minCu,omitempty"`
}

func (s EditWorkspaceQueueRequestResourceSpec) String() string {
  return dara.Prettify(s)
}

func (s EditWorkspaceQueueRequestResourceSpec) GoString() string {
  return s.String()
}

func (s *EditWorkspaceQueueRequestResourceSpec) GetCu() *int64  {
  return s.Cu
}

func (s *EditWorkspaceQueueRequestResourceSpec) GetExclusive() *bool  {
  return s.Exclusive
}

func (s *EditWorkspaceQueueRequestResourceSpec) GetGpu() *int32  {
  return s.Gpu
}

func (s *EditWorkspaceQueueRequestResourceSpec) GetGpuMachineNum() *int32  {
  return s.GpuMachineNum
}

func (s *EditWorkspaceQueueRequestResourceSpec) GetMaxCu() *int64  {
  return s.MaxCu
}

func (s *EditWorkspaceQueueRequestResourceSpec) GetMinCu() *int32  {
  return s.MinCu
}

func (s *EditWorkspaceQueueRequestResourceSpec) SetCu(v int64) *EditWorkspaceQueueRequestResourceSpec {
  s.Cu = &v
  return s
}

func (s *EditWorkspaceQueueRequestResourceSpec) SetExclusive(v bool) *EditWorkspaceQueueRequestResourceSpec {
  s.Exclusive = &v
  return s
}

func (s *EditWorkspaceQueueRequestResourceSpec) SetGpu(v int32) *EditWorkspaceQueueRequestResourceSpec {
  s.Gpu = &v
  return s
}

func (s *EditWorkspaceQueueRequestResourceSpec) SetGpuMachineNum(v int32) *EditWorkspaceQueueRequestResourceSpec {
  s.GpuMachineNum = &v
  return s
}

func (s *EditWorkspaceQueueRequestResourceSpec) SetMaxCu(v int64) *EditWorkspaceQueueRequestResourceSpec {
  s.MaxCu = &v
  return s
}

func (s *EditWorkspaceQueueRequestResourceSpec) SetMinCu(v int32) *EditWorkspaceQueueRequestResourceSpec {
  s.MinCu = &v
  return s
}

func (s *EditWorkspaceQueueRequestResourceSpec) Validate() error {
  return dara.Validate(s)
}


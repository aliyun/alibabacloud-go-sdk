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
  // The environment type of the queue.
  Environments []*string `json:"environments,omitempty" xml:"environments,omitempty" type:"Repeated"`
  // The list of GPU instance types.
  GpuSpec []*string `json:"gpuSpec,omitempty" xml:"gpuSpec,omitempty" type:"Repeated"`
  // The ID of the subscription GPU quota instance.
  // 
  // example:
  // 
  // i-bp1gpuexample****
  InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
  // The resource specifications.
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
  // The maximum resource limit for the workspace queue.
  // 
  // example:
  // 
  // 1000
  Cu *int64 `json:"cu,omitempty" xml:"cu,omitempty"`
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

func (s *EditWorkspaceQueueRequestResourceSpec) GetGpu() *int32  {
  return s.Gpu
}

func (s *EditWorkspaceQueueRequestResourceSpec) GetGpuMachineNum() *int32  {
  return s.GpuMachineNum
}

func (s *EditWorkspaceQueueRequestResourceSpec) GetMaxCu() *int64  {
  return s.MaxCu
}

func (s *EditWorkspaceQueueRequestResourceSpec) SetCu(v int64) *EditWorkspaceQueueRequestResourceSpec {
  s.Cu = &v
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

func (s *EditWorkspaceQueueRequestResourceSpec) Validate() error {
  return dara.Validate(s)
}


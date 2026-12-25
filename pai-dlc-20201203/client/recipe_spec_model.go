// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRecipeSpec interface {
	dara.Model
	String() string
	GoString() string
	SetCPU(v string) *RecipeSpec
	GetCPU() *string
	SetEcsSpec(v string) *RecipeSpec
	GetEcsSpec() *string
	SetGPU(v string) *RecipeSpec
	GetGPU() *string
	SetGPUType(v string) *RecipeSpec
	GetGPUType() *string
	SetMemory(v string) *RecipeSpec
	GetMemory() *string
	SetPodCount(v int32) *RecipeSpec
	GetPodCount() *int32
	SetQuotaId(v string) *RecipeSpec
	GetQuotaId() *string
	SetSharedMemory(v string) *RecipeSpec
	GetSharedMemory() *string
}

type RecipeSpec struct {
	// 单个 Pod 的 CPU 规格，Kubernetes quantity 字符串（如 "4"）
	//
	// example:
	//
	// 4
	CPU *string `json:"CPU,omitempty" xml:"CPU,omitempty"`
	// ECS 实例规格名称。当前启动 RLJob 时不支持此字段，请省略；非空值会返回 Recipe.InvalidParameter。示例仅说明名称格式。
	//
	// example:
	//
	// ecs.gn7i-c8g1.2xlarge
	EcsSpec *string `json:"EcsSpec,omitempty" xml:"EcsSpec,omitempty"`
	// 单个 Pod 的 GPU 数量（如 "1"）
	//
	// example:
	//
	// 1
	GPU *string `json:"GPU,omitempty" xml:"GPU,omitempty"`
	// 显卡类型（如 "A100"），支持值从既有配额 / 规格 API 获取
	//
	// example:
	//
	// A100
	GPUType *string `json:"GPUType,omitempty" xml:"GPUType,omitempty"`
	// 单个 Pod 的内存规格，Kubernetes quantity 字符串（如 "8Gi"），指主机内存而非 GPU 显存
	//
	// example:
	//
	// 8Gi
	Memory *string `json:"Memory,omitempty" xml:"Memory,omitempty"`
	// 该条目的 Pod 数量，缺省 1；仅当大于 0 时生效，否则由下游 RLJob 采用默认值 1
	//
	// example:
	//
	// 1
	PodCount *int32 `json:"PodCount,omitempty" xml:"PodCount,omitempty"`
	// 配额 ID；当前 RLJob 启动路径要求单一配额，多配额尚不支持
	//
	// example:
	//
	// quotag2uo09dyp40
	QuotaId *string `json:"QuotaId,omitempty" xml:"QuotaId,omitempty"`
	// 单个 Pod 的共享内存规格，Kubernetes quantity 字符串（如 "4Gi"）
	//
	// example:
	//
	// 4Gi
	SharedMemory *string `json:"SharedMemory,omitempty" xml:"SharedMemory,omitempty"`
}

func (s RecipeSpec) String() string {
	return dara.Prettify(s)
}

func (s RecipeSpec) GoString() string {
	return s.String()
}

func (s *RecipeSpec) GetCPU() *string {
	return s.CPU
}

func (s *RecipeSpec) GetEcsSpec() *string {
	return s.EcsSpec
}

func (s *RecipeSpec) GetGPU() *string {
	return s.GPU
}

func (s *RecipeSpec) GetGPUType() *string {
	return s.GPUType
}

func (s *RecipeSpec) GetMemory() *string {
	return s.Memory
}

func (s *RecipeSpec) GetPodCount() *int32 {
	return s.PodCount
}

func (s *RecipeSpec) GetQuotaId() *string {
	return s.QuotaId
}

func (s *RecipeSpec) GetSharedMemory() *string {
	return s.SharedMemory
}

func (s *RecipeSpec) SetCPU(v string) *RecipeSpec {
	s.CPU = &v
	return s
}

func (s *RecipeSpec) SetEcsSpec(v string) *RecipeSpec {
	s.EcsSpec = &v
	return s
}

func (s *RecipeSpec) SetGPU(v string) *RecipeSpec {
	s.GPU = &v
	return s
}

func (s *RecipeSpec) SetGPUType(v string) *RecipeSpec {
	s.GPUType = &v
	return s
}

func (s *RecipeSpec) SetMemory(v string) *RecipeSpec {
	s.Memory = &v
	return s
}

func (s *RecipeSpec) SetPodCount(v int32) *RecipeSpec {
	s.PodCount = &v
	return s
}

func (s *RecipeSpec) SetQuotaId(v string) *RecipeSpec {
	s.QuotaId = &v
	return s
}

func (s *RecipeSpec) SetSharedMemory(v string) *RecipeSpec {
	s.SharedMemory = &v
	return s
}

func (s *RecipeSpec) Validate() error {
	return dara.Validate(s)
}

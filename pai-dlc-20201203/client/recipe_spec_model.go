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
	// The CPU specification of a single pod, represented as a Kubernetes quantity string such as "4".
	//
	// example:
	//
	// 4
	CPU *string `json:"CPU,omitempty" xml:"CPU,omitempty"`
	// The name of the ECS instance specification. This field is not supported when starting an RLJob. Omit this field. A non-empty value returns Recipe.InvalidParameter. The example only illustrates the name format.
	//
	// example:
	//
	// ecs.gn7i-c8g1.2xlarge
	EcsSpec *string `json:"EcsSpec,omitempty" xml:"EcsSpec,omitempty"`
	// The number of GPUs for a single pod, such as "1".
	//
	// example:
	//
	// 1
	GPU *string `json:"GPU,omitempty" xml:"GPU,omitempty"`
	// The GPU type, such as "A100". You can obtain the supported values from the existing quota or specification API.
	//
	// example:
	//
	// A100
	GPUType *string `json:"GPUType,omitempty" xml:"GPUType,omitempty"`
	// The memory specification of a single pod, represented as a Kubernetes quantity string such as "8Gi". This refers to the host memory rather than the GPU memory.
	//
	// example:
	//
	// 8Gi
	Memory *string `json:"Memory,omitempty" xml:"Memory,omitempty"`
	// The number of pods for the entry. The default value is 1. This parameter takes effect only when the value is greater than 0. Otherwise, the downstream RLJob uses the default value of 1.
	//
	// example:
	//
	// 1
	PodCount *int32 `json:"PodCount,omitempty" xml:"PodCount,omitempty"`
	// The quota ID. The current RLJob startup path requires a single quota. Multiple quotas are not supported.
	//
	// example:
	//
	// quotag2uo09dyp40
	QuotaId *string `json:"QuotaId,omitempty" xml:"QuotaId,omitempty"`
	// The shared memory specification of a single pod, represented as a Kubernetes quantity string such as "4Gi".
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

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRLJobSpec interface {
	dara.Model
	String() string
	GoString() string
	SetImage(v string) *RLJobSpec
	GetImage() *string
	SetPodCount(v int32) *RLJobSpec
	GetPodCount() *int32
	SetQuotaId(v string) *RLJobSpec
	GetQuotaId() *string
	SetResourceConfig(v *ResourceConfig) *RLJobSpec
	GetResourceConfig() *ResourceConfig
	SetType(v string) *RLJobSpec
	GetType() *string
}

type RLJobSpec struct {
	// The image used by the resource pool. Accepts a tag or a SHA-256 digest. If no recipe is specified and the required resource pool is provided, the image can be omitted and the default image configured by the platform for the resource pool is used. If there is no unique default image, it must be explicitly specified.
	//
	// example:
	//
	// registry.example.com/rls/verl@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
	Image *string `json:"Image,omitempty" xml:"Image,omitempty"`
	// The number of worker nodes for the resource entry. Default value: 1. The value must be a positive integer. Auxiliary nodes managed by the platform are not included.
	//
	// example:
	//
	// 1
	PodCount *int32 `json:"PodCount,omitempty" xml:"PodCount,omitempty"`
	// The resource pool quota ID. If omitted, the job-level ResourceId is used. Different resource pools can specify different quotas. When multiple quotas are used, each pool must explicitly specify a quota, and the quota of the train pool is the primary quota for the job. Each quota must be authorized in the job workspace and belong to the same VPC.
	//
	// example:
	//
	// quotag2uo09dyp40
	QuotaId *string `json:"QuotaId,omitempty" xml:"QuotaId,omitempty"`
	// The resource specifications for each pod. All values are strings. CPU and Memory must be positive values. If GPU is omitted, it indicates a CPU resource pool. If provided, it must be a positive integer. GPUType can be omitted and can be determined from the parsed job or quota information. If the quota has multiple GPU types and the target type is not yet determined, it must be explicitly specified. SharedMemory is optional. The final resource combination must also meet the topology constraints of the selected framework, entry point, and TrainerMode.
	//
	// This parameter is required.
	ResourceConfig *ResourceConfig `json:"ResourceConfig,omitempty" xml:"ResourceConfig,omitempty"`
	// The resource role. This parameter is required. Use the lowercase train or rollout. The value must be unique within JobSpecs. The rollout/train in the documentation indicates a choice between the two and is not a literal value that can be directly submitted.
	//
	// This parameter is required.
	//
	// example:
	//
	// train
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s RLJobSpec) String() string {
	return dara.Prettify(s)
}

func (s RLJobSpec) GoString() string {
	return s.String()
}

func (s *RLJobSpec) GetImage() *string {
	return s.Image
}

func (s *RLJobSpec) GetPodCount() *int32 {
	return s.PodCount
}

func (s *RLJobSpec) GetQuotaId() *string {
	return s.QuotaId
}

func (s *RLJobSpec) GetResourceConfig() *ResourceConfig {
	return s.ResourceConfig
}

func (s *RLJobSpec) GetType() *string {
	return s.Type
}

func (s *RLJobSpec) SetImage(v string) *RLJobSpec {
	s.Image = &v
	return s
}

func (s *RLJobSpec) SetPodCount(v int32) *RLJobSpec {
	s.PodCount = &v
	return s
}

func (s *RLJobSpec) SetQuotaId(v string) *RLJobSpec {
	s.QuotaId = &v
	return s
}

func (s *RLJobSpec) SetResourceConfig(v *ResourceConfig) *RLJobSpec {
	s.ResourceConfig = v
	return s
}

func (s *RLJobSpec) SetType(v string) *RLJobSpec {
	s.Type = &v
	return s
}

func (s *RLJobSpec) Validate() error {
	if s.ResourceConfig != nil {
		if err := s.ResourceConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

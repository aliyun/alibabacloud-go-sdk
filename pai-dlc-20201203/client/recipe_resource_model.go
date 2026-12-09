// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRecipeResource interface {
	dara.Model
	String() string
	GoString() string
	SetResourceType(v string) *RecipeResource
	GetResourceType() *string
	SetSpecs(v []*RecipeSpec) *RecipeResource
	GetSpecs() []*RecipeSpec
}

type RecipeResource struct {
	// The resource pool type. Valid values: train, eval, and inference. If left empty, the storage layer uses the default value based on the slot. For training child tables, TrainResource must be train and InferenceResource must be inference. For evaluation child tables, the resource must be eval. Cross-type sharing is not allowed.
	//
	// example:
	//
	// train
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
	// The resource specification JSON array. It uses the CustomJob resource shape with flat pod_count, ecs_spec, cpu, memory, gpu, gpu_type, shared_memory, and quota_id fields. This parameter is passed through as-is and is required. Currently, the path for starting an RLJob from a Recipe only consumes a single train specification and a single quota, and does not support ecs_spec. Support for multiple specifications, multiple quotas, and ecs_spec is pending availability on the RLJob side.
	//
	// This parameter is required.
	//
	// example:
	//
	// [{"PodCount":1,"CPU":"4","Memory":"8Gi","GPU":"1","GPUType":"A100","QuotaId":"quotag2uo09dyp40"}]
	Specs []*RecipeSpec `json:"Specs,omitempty" xml:"Specs,omitempty" type:"Repeated"`
}

func (s RecipeResource) String() string {
	return dara.Prettify(s)
}

func (s RecipeResource) GoString() string {
	return s.String()
}

func (s *RecipeResource) GetResourceType() *string {
	return s.ResourceType
}

func (s *RecipeResource) GetSpecs() []*RecipeSpec {
	return s.Specs
}

func (s *RecipeResource) SetResourceType(v string) *RecipeResource {
	s.ResourceType = &v
	return s
}

func (s *RecipeResource) SetSpecs(v []*RecipeSpec) *RecipeResource {
	s.Specs = v
	return s
}

func (s *RecipeResource) Validate() error {
	if s.Specs != nil {
		for _, item := range s.Specs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

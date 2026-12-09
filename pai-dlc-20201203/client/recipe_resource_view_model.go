// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRecipeResourceView interface {
	dara.Model
	String() string
	GoString() string
	SetResourceId(v int64) *RecipeResourceView
	GetResourceId() *int64
	SetResourceType(v string) *RecipeResourceView
	GetResourceType() *string
	SetSpecs(v []*RecipeSpec) *RecipeResourceView
	GetSpecs() []*RecipeSpec
}

type RecipeResourceView struct {
	// The resource pool row ID.
	//
	// example:
	//
	// 1001
	ResourceId *int64 `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// The resource pool type. Valid values: train and eval.
	//
	// example:
	//
	// train
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
	// The list of resource specifications. It uses the CustomJob resource shape (isomorphic to the open_struct_RecipeSpec input parameter) and returns the stored values.
	//
	// example:
	//
	// [{"PodCount":1,"CPU":"4","Memory":"8Gi","GPU":"1","GPUType":"A100","QuotaId":"quotag2uo09dyp40"}]
	Specs []*RecipeSpec `json:"Specs,omitempty" xml:"Specs,omitempty" type:"Repeated"`
}

func (s RecipeResourceView) String() string {
	return dara.Prettify(s)
}

func (s RecipeResourceView) GoString() string {
	return s.String()
}

func (s *RecipeResourceView) GetResourceId() *int64 {
	return s.ResourceId
}

func (s *RecipeResourceView) GetResourceType() *string {
	return s.ResourceType
}

func (s *RecipeResourceView) GetSpecs() []*RecipeSpec {
	return s.Specs
}

func (s *RecipeResourceView) SetResourceId(v int64) *RecipeResourceView {
	s.ResourceId = &v
	return s
}

func (s *RecipeResourceView) SetResourceType(v string) *RecipeResourceView {
	s.ResourceType = &v
	return s
}

func (s *RecipeResourceView) SetSpecs(v []*RecipeSpec) *RecipeResourceView {
	s.Specs = v
	return s
}

func (s *RecipeResourceView) Validate() error {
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

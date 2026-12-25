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
	// 资源池行 ID
	//
	// example:
	//
	// 1001
	ResourceId *int64 `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// 资源池类型，取值：train / eval
	//
	// example:
	//
	// train
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
	// 资源规格列表，采用 CustomJob 资源形状（与入参 open_struct_RecipeSpec 同构），回显存储值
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

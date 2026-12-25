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
	// 资源池类型，取值：train / eval / inference；留空则由存储层按所属槽位默认，训练子表的 TrainResource 必须为 train、InferenceResource 必须为 inference，评测子表的资源必须为 eval，不允许跨类型共享
	//
	// example:
	//
	// train
	ResourceType *string `json:"ResourceType,omitempty" xml:"ResourceType,omitempty"`
	// 资源规格 JSON 数组，采用 CustomJob 资源形状（扁平的 pod_count / ecs_spec / cpu / memory / gpu / gpu_type / shared_memory / quota_id）；原样透传，必填。当前由 Recipe 启动 RLJob 的路径只消费单个 train 规格、单一配额且不支持 ecs_spec，多规格 / 多配额 / ecs_spec 需待 RLJob 侧开放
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

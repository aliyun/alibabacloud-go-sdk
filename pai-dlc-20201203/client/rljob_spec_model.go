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
	// 接受 tag 或 sha256 摘要。未指定配方且已提供所需资源池时，可省略镜像并使用平台为该资源池配置的默认镜像；无唯一默认镜像时须显式指定。
	//
	// example:
	//
	// registry.example.com/rls/verl@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
	Image *string `json:"Image,omitempty" xml:"Image,omitempty"`
	// 该资源条目的工作节点数量，默认 1，必须为正整数；不包括平台管理的辅助节点。
	//
	// example:
	//
	// 1
	PodCount *int32 `json:"PodCount,omitempty" xml:"PodCount,omitempty"`
	// 资源池配额 ID；省略时使用作业级 ResourceId。不同资源池可指定不同配额；使用多个配额时每个池必须显式指定，train 池的配额为作业主配额。各配额均须已在作业工作空间授权且属于同一 VPC
	//
	// example:
	//
	// quotag2uo09dyp40
	QuotaId *string `json:"QuotaId,omitempty" xml:"QuotaId,omitempty"`
	// 每个 Pod 的资源规格，所有值均为字符串。CPU、Memory 必须为正值；GPU 省略时为 CPU 资源池，提供时必须为正整数。GPUType 可省略，并可从已解析的作业或配额信息中确定；若配额存在多种 GPU 类型且尚未确定目标类型，必须显式指定。SharedMemory 可选。最终资源组合还须满足所选框架、入口与 TrainerMode 的拓扑约束。
	//
	// This parameter is required.
	ResourceConfig *ResourceConfig `json:"ResourceConfig,omitempty" xml:"ResourceConfig,omitempty"`
	// 资源角色，必填，使用小写 train 或 rollout，在 JobSpecs 内唯一。文档中的 rollout/train 表示二选一，不是可直接提交的字面值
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

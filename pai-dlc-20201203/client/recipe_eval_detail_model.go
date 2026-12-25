// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRecipeEvalDetail interface {
	dara.Model
	String() string
	GoString() string
	SetCommand(v string) *RecipeEvalDetail
	GetCommand() *string
	SetEnvs(v map[string]*string) *RecipeEvalDetail
	GetEnvs() map[string]*string
	SetImage(v string) *RecipeEvalDetail
	GetImage() *string
	SetIsDefaultDetail(v bool) *RecipeEvalDetail
	GetIsDefaultDetail() *bool
	SetModel(v string) *RecipeEvalDetail
	GetModel() *string
	SetParamsJson(v map[string]interface{}) *RecipeEvalDetail
	GetParamsJson() map[string]interface{}
	SetRenderer(v string) *RecipeEvalDetail
	GetRenderer() *string
	SetResource(v *RecipeResource) *RecipeEvalDetail
	GetResource() *RecipeResource
	SetResourceId(v int64) *RecipeEvalDetail
	GetResourceId() *int64
	SetRuntimeMinutes(v int32) *RecipeEvalDetail
	GetRuntimeMinutes() *int32
}

type RecipeEvalDetail struct {
	// 评测启动命令（argv 形态）。选填：留空表示模板不表态，建作业时由调用方供给；参数层的字符串型 pai.entrypoint（模块形态）优先于本字段，此时 Command 存而不生效
	//
	// example:
	//
	// python -m verl.trainer.main_ppo val_only=true
	Command *string `json:"Command,omitempty" xml:"Command,omitempty"`
	// 模板环境变量，map<string,string>；评测作业取本子表的值（与训练子表各自独立，因为两侧镜像不同）。建作业时与请求的 Envs 按 key 合并，同名以请求为准；禁止放入凭据，以 _PAI_PRIVATE_ENV_ 开头的名字会被拒
	//
	// example:
	//
	// {"PYTHONPATH":"/opt/eval/verl"}
	Envs map[string]*string `json:"Envs,omitempty" xml:"Envs,omitempty"`
	// 评测镜像。选填：留空表示模板不表态，建作业时由调用方供给。填写时必须固定到 sha256 摘要（name@sha256:<64 位十六进制>）或显式 tag（name:tag）；裸镜像名（隐式 :latest）会被拒绝
	//
	// example:
	//
	// registry.example.com/rls/verl@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
	Image *string `json:"Image,omitempty" xml:"Image,omitempty"`
	// 仅平台调用方可置 true，且仍须通过本次 WorkspaceId 的 RAM 鉴权。custom 发布的默认限其工作空间；官方 preset 发布的默认不绑定用户空间，作为公共官方回退。继承先查当前空间默认，再回退公共官方默认。false 为普通明细，不参加默认继承，但通过来源 Recipe 的读取鉴权后仍可按 ID 引用；其他空空间明细不会自动公开。
	//
	// example:
	//
	// false
	IsDefaultDetail *bool `json:"IsDefaultDetail,omitempty" xml:"IsDefaultDetail,omitempty"`
	// 子表所属模型名；留空则继承主行 Model
	//
	// example:
	//
	// qwen
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// 框架默认参数层，原始 JSON 对象；作为默认值层，创建时不做保留键校验，出现时必须是合法 JSON
	//
	// example:
	//
	// {"data.val_files":["/mnt/input/gsm8k/test.parquet"]}
	ParamsJson map[string]interface{} `json:"ParamsJson,omitempty" xml:"ParamsJson,omitempty"`
	// 配置渲染器，取值：hydra；一期仅实现 hydra，留空即默认
	//
	// example:
	//
	// hydra
	Renderer *string `json:"Renderer,omitempty" xml:"Renderer,omitempty"`
	// 内联资源池；与 ResourceId 二选一，内联资源必须为 eval 类型。引用既有池时须满足来源 Recipe 的工作空间范围和读取权限。
	Resource *RecipeResource `json:"Resource,omitempty" xml:"Resource,omitempty"`
	// 引用既有评测资源池行 ID；与 Resource 二选一，不存在返回 Recipe.InvalidParameter（400），原有资源类型校验保持。该行须从当前租户及工作空间的来源 Recipe 或公共官方来源 Recipe 到达，同时通过本次 paidlc:CreateRecipe 与来源 paidlc:GetRecipe 鉴权；同一行的任一可读来源即可，无需 SourceRecipeId。
	//
	// example:
	//
	// 1002
	ResourceId *int64 `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// 预计运行时长（分钟），须 >= 0；0 与缺省均表示模板不表态，作业不设运行时长上限（无平台默认值）
	//
	// example:
	//
	// 30
	RuntimeMinutes *int32 `json:"RuntimeMinutes,omitempty" xml:"RuntimeMinutes,omitempty"`
}

func (s RecipeEvalDetail) String() string {
	return dara.Prettify(s)
}

func (s RecipeEvalDetail) GoString() string {
	return s.String()
}

func (s *RecipeEvalDetail) GetCommand() *string {
	return s.Command
}

func (s *RecipeEvalDetail) GetEnvs() map[string]*string {
	return s.Envs
}

func (s *RecipeEvalDetail) GetImage() *string {
	return s.Image
}

func (s *RecipeEvalDetail) GetIsDefaultDetail() *bool {
	return s.IsDefaultDetail
}

func (s *RecipeEvalDetail) GetModel() *string {
	return s.Model
}

func (s *RecipeEvalDetail) GetParamsJson() map[string]interface{} {
	return s.ParamsJson
}

func (s *RecipeEvalDetail) GetRenderer() *string {
	return s.Renderer
}

func (s *RecipeEvalDetail) GetResource() *RecipeResource {
	return s.Resource
}

func (s *RecipeEvalDetail) GetResourceId() *int64 {
	return s.ResourceId
}

func (s *RecipeEvalDetail) GetRuntimeMinutes() *int32 {
	return s.RuntimeMinutes
}

func (s *RecipeEvalDetail) SetCommand(v string) *RecipeEvalDetail {
	s.Command = &v
	return s
}

func (s *RecipeEvalDetail) SetEnvs(v map[string]*string) *RecipeEvalDetail {
	s.Envs = v
	return s
}

func (s *RecipeEvalDetail) SetImage(v string) *RecipeEvalDetail {
	s.Image = &v
	return s
}

func (s *RecipeEvalDetail) SetIsDefaultDetail(v bool) *RecipeEvalDetail {
	s.IsDefaultDetail = &v
	return s
}

func (s *RecipeEvalDetail) SetModel(v string) *RecipeEvalDetail {
	s.Model = &v
	return s
}

func (s *RecipeEvalDetail) SetParamsJson(v map[string]interface{}) *RecipeEvalDetail {
	s.ParamsJson = v
	return s
}

func (s *RecipeEvalDetail) SetRenderer(v string) *RecipeEvalDetail {
	s.Renderer = &v
	return s
}

func (s *RecipeEvalDetail) SetResource(v *RecipeResource) *RecipeEvalDetail {
	s.Resource = v
	return s
}

func (s *RecipeEvalDetail) SetResourceId(v int64) *RecipeEvalDetail {
	s.ResourceId = &v
	return s
}

func (s *RecipeEvalDetail) SetRuntimeMinutes(v int32) *RecipeEvalDetail {
	s.RuntimeMinutes = &v
	return s
}

func (s *RecipeEvalDetail) Validate() error {
	if s.Resource != nil {
		if err := s.Resource.Validate(); err != nil {
			return err
		}
	}
	return nil
}

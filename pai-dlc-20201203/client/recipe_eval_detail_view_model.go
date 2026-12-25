// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRecipeEvalDetailView interface {
	dara.Model
	String() string
	GoString() string
	SetCommand(v string) *RecipeEvalDetailView
	GetCommand() *string
	SetDetailId(v int64) *RecipeEvalDetailView
	GetDetailId() *int64
	SetEnvs(v map[string]*string) *RecipeEvalDetailView
	GetEnvs() map[string]*string
	SetImage(v string) *RecipeEvalDetailView
	GetImage() *string
	SetIsDefaultDetail(v bool) *RecipeEvalDetailView
	GetIsDefaultDetail() *bool
	SetModel(v string) *RecipeEvalDetailView
	GetModel() *string
	SetParamsJson(v map[string]interface{}) *RecipeEvalDetailView
	GetParamsJson() map[string]interface{}
	SetRenderer(v string) *RecipeEvalDetailView
	GetRenderer() *string
	SetResource(v *RecipeResourceView) *RecipeEvalDetailView
	GetResource() *RecipeResourceView
	SetRuntimeMinutes(v int32) *RecipeEvalDetailView
	GetRuntimeMinutes() *int32
}

type RecipeEvalDetailView struct {
	// 评测启动命令
	//
	// example:
	//
	// python -m verl.trainer.main_ppo val_only=true
	Command *string `json:"Command,omitempty" xml:"Command,omitempty"`
	// 评测子表行 ID，恒为具体解析出的行
	//
	// example:
	//
	// 3001
	DetailId *int64 `json:"DetailId,omitempty" xml:"DetailId,omitempty"`
	// 评测子表的模板环境变量，map<string,string>，含值全量回显（不脱敏）；因此模板内不得存放凭据。Mode=Eval 的作业取本子表的值，与训练子表各自独立
	//
	// example:
	//
	// {"PYTHONPATH":"/opt/eval/verl"}
	Envs map[string]*string `json:"Envs,omitempty" xml:"Envs,omitempty"`
	// 评测镜像，digest 固定
	//
	// example:
	//
	// registry.example.com/rls/verl@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
	Image *string `json:"Image,omitempty" xml:"Image,omitempty"`
	// 是否由平台显式发布为共享默认评测子表。解析先查当前工作空间默认，再回退官方预置发布的公共默认。false 为私有明细；其他空空间明细不会自动作为公共默认。继承仍需当前操作工作空间 RAM 权限。
	//
	// example:
	//
	// false
	IsDefaultDetail *bool `json:"IsDefaultDetail,omitempty" xml:"IsDefaultDetail,omitempty"`
	// 子表所属模型名
	//
	// example:
	//
	// qwen
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// 框架默认参数层，原始 JSON 对象回显
	//
	// example:
	//
	// {"data.val_files":["/mnt/input/gsm8k/test.parquet"]}
	ParamsJson map[string]interface{} `json:"ParamsJson,omitempty" xml:"ParamsJson,omitempty"`
	// 配置渲染器，取值：hydra
	//
	// example:
	//
	// hydra
	Renderer *string `json:"Renderer,omitempty" xml:"Renderer,omitempty"`
	// 已解析的评测资源池
	Resource *RecipeResourceView `json:"Resource,omitempty" xml:"Resource,omitempty"`
	// 预计运行时长（分钟）；0 表示模板不表态，作业不设运行时长上限
	//
	// example:
	//
	// 30
	RuntimeMinutes *int32 `json:"RuntimeMinutes,omitempty" xml:"RuntimeMinutes,omitempty"`
}

func (s RecipeEvalDetailView) String() string {
	return dara.Prettify(s)
}

func (s RecipeEvalDetailView) GoString() string {
	return s.String()
}

func (s *RecipeEvalDetailView) GetCommand() *string {
	return s.Command
}

func (s *RecipeEvalDetailView) GetDetailId() *int64 {
	return s.DetailId
}

func (s *RecipeEvalDetailView) GetEnvs() map[string]*string {
	return s.Envs
}

func (s *RecipeEvalDetailView) GetImage() *string {
	return s.Image
}

func (s *RecipeEvalDetailView) GetIsDefaultDetail() *bool {
	return s.IsDefaultDetail
}

func (s *RecipeEvalDetailView) GetModel() *string {
	return s.Model
}

func (s *RecipeEvalDetailView) GetParamsJson() map[string]interface{} {
	return s.ParamsJson
}

func (s *RecipeEvalDetailView) GetRenderer() *string {
	return s.Renderer
}

func (s *RecipeEvalDetailView) GetResource() *RecipeResourceView {
	return s.Resource
}

func (s *RecipeEvalDetailView) GetRuntimeMinutes() *int32 {
	return s.RuntimeMinutes
}

func (s *RecipeEvalDetailView) SetCommand(v string) *RecipeEvalDetailView {
	s.Command = &v
	return s
}

func (s *RecipeEvalDetailView) SetDetailId(v int64) *RecipeEvalDetailView {
	s.DetailId = &v
	return s
}

func (s *RecipeEvalDetailView) SetEnvs(v map[string]*string) *RecipeEvalDetailView {
	s.Envs = v
	return s
}

func (s *RecipeEvalDetailView) SetImage(v string) *RecipeEvalDetailView {
	s.Image = &v
	return s
}

func (s *RecipeEvalDetailView) SetIsDefaultDetail(v bool) *RecipeEvalDetailView {
	s.IsDefaultDetail = &v
	return s
}

func (s *RecipeEvalDetailView) SetModel(v string) *RecipeEvalDetailView {
	s.Model = &v
	return s
}

func (s *RecipeEvalDetailView) SetParamsJson(v map[string]interface{}) *RecipeEvalDetailView {
	s.ParamsJson = v
	return s
}

func (s *RecipeEvalDetailView) SetRenderer(v string) *RecipeEvalDetailView {
	s.Renderer = &v
	return s
}

func (s *RecipeEvalDetailView) SetResource(v *RecipeResourceView) *RecipeEvalDetailView {
	s.Resource = v
	return s
}

func (s *RecipeEvalDetailView) SetRuntimeMinutes(v int32) *RecipeEvalDetailView {
	s.RuntimeMinutes = &v
	return s
}

func (s *RecipeEvalDetailView) Validate() error {
	if s.Resource != nil {
		if err := s.Resource.Validate(); err != nil {
			return err
		}
	}
	return nil
}

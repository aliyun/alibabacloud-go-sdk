// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRecipeTrainDetailView interface {
	dara.Model
	String() string
	GoString() string
	SetCommand(v string) *RecipeTrainDetailView
	GetCommand() *string
	SetDetailId(v int64) *RecipeTrainDetailView
	GetDetailId() *int64
	SetEnvs(v map[string]*string) *RecipeTrainDetailView
	GetEnvs() map[string]*string
	SetImage(v string) *RecipeTrainDetailView
	GetImage() *string
	SetInferenceImage(v string) *RecipeTrainDetailView
	GetInferenceImage() *string
	SetInferenceParamsJson(v map[string]interface{}) *RecipeTrainDetailView
	GetInferenceParamsJson() map[string]interface{}
	SetInferenceResource(v *RecipeResourceView) *RecipeTrainDetailView
	GetInferenceResource() *RecipeResourceView
	SetIsDefaultDetail(v bool) *RecipeTrainDetailView
	GetIsDefaultDetail() *bool
	SetModel(v string) *RecipeTrainDetailView
	GetModel() *string
	SetRenderer(v string) *RecipeTrainDetailView
	GetRenderer() *string
	SetRuntimeMinutes(v int32) *RecipeTrainDetailView
	GetRuntimeMinutes() *int32
	SetSaveIntervalStepsDefault(v int32) *RecipeTrainDetailView
	GetSaveIntervalStepsDefault() *int32
	SetTrainResource(v *RecipeResourceView) *RecipeTrainDetailView
	GetTrainResource() *RecipeResourceView
	SetTrainerMode(v string) *RecipeTrainDetailView
	GetTrainerMode() *string
	SetTrainingParamsJson(v map[string]interface{}) *RecipeTrainDetailView
	GetTrainingParamsJson() map[string]interface{}
}

type RecipeTrainDetailView struct {
	// 训练启动命令
	//
	// example:
	//
	// python -m verl.trainer.main_ppo
	Command *string `json:"Command,omitempty" xml:"Command,omitempty"`
	// 训练子表行 ID，恒为具体解析出的行
	//
	// example:
	//
	// 2001
	DetailId *int64 `json:"DetailId,omitempty" xml:"DetailId,omitempty"`
	// 训练子表的模板环境变量，map<string,string>，含值全量回显（不脱敏）；因此模板内不得存放凭据。为空表示模板不设环境变量；建作业时与请求 Envs 按 key 合并且同名以请求为准
	//
	// example:
	//
	// {"PYTHONPATH":"/workspace/verl"}
	Envs map[string]*string `json:"Envs,omitempty" xml:"Envs,omitempty"`
	// 训练镜像，digest 固定
	//
	// example:
	//
	// registry.example.com/rls/verl@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
	Image *string `json:"Image,omitempty" xml:"Image,omitempty"`
	// 推理侧（rollout）镜像，digest 固定；仅 TrainerMode=SeparateAsync 时被建作业消费，为空表示模板未提供推理侧镜像
	//
	// example:
	//
	// registry.example.com/rls/sglang@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
	InferenceImage *string `json:"InferenceImage,omitempty" xml:"InferenceImage,omitempty"`
	// 推理侧框架默认参数层，原始 JSON 对象回显；仅 TrainerMode=SeparateAsync 时参与合并并压过 TrainingParamsJson，其余形态下回显但不生效
	//
	// example:
	//
	// {"actor_rollout_ref.rollout.name":"sglang","trainer.disaggregated.enable":true}
	InferenceParamsJson map[string]interface{} `json:"InferenceParamsJson,omitempty" xml:"InferenceParamsJson,omitempty"`
	// 已解析的推理侧资源池（inference 类型）；仅 TrainerMode=SeparateAsync 时被建作业消费，为空表示模板未提供推理侧资源
	InferenceResource *RecipeResourceView `json:"InferenceResource,omitempty" xml:"InferenceResource,omitempty"`
	// 是否由平台显式发布为共享默认训练子表。解析先查当前工作空间默认，再回退官方预置发布的公共默认。false 为私有明细；其他空空间明细不会自动作为公共默认。继承仍需当前操作工作空间 RAM 权限。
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
	// 配置渲染器，取值：hydra
	//
	// example:
	//
	// hydra
	Renderer *string `json:"Renderer,omitempty" xml:"Renderer,omitempty"`
	// 预计运行时长（分钟）；0 表示模板不表态，作业不设运行时长上限
	//
	// example:
	//
	// 120
	RuntimeMinutes *int32 `json:"RuntimeMinutes,omitempty" xml:"RuntimeMinutes,omitempty"`
	// 默认 checkpoint 保存间隔步数；-1 表示不保存
	//
	// example:
	//
	// 10
	SaveIntervalStepsDefault *int32 `json:"SaveIntervalStepsDefault,omitempty" xml:"SaveIntervalStepsDefault,omitempty"`
	// 已解析的训练侧资源池
	TrainResource *RecipeResourceView `json:"TrainResource,omitempty" xml:"TrainResource,omitempty"`
	// 训推执行形态，取值：Sync / ColocateAsync / SeparateAsync
	//
	// example:
	//
	// Sync
	TrainerMode *string `json:"TrainerMode,omitempty" xml:"TrainerMode,omitempty"`
	// 训练侧框架默认参数层，原始 JSON 对象回显
	//
	// example:
	//
	// {"algorithm.adv_estimator":"gae"}
	TrainingParamsJson map[string]interface{} `json:"TrainingParamsJson,omitempty" xml:"TrainingParamsJson,omitempty"`
}

func (s RecipeTrainDetailView) String() string {
	return dara.Prettify(s)
}

func (s RecipeTrainDetailView) GoString() string {
	return s.String()
}

func (s *RecipeTrainDetailView) GetCommand() *string {
	return s.Command
}

func (s *RecipeTrainDetailView) GetDetailId() *int64 {
	return s.DetailId
}

func (s *RecipeTrainDetailView) GetEnvs() map[string]*string {
	return s.Envs
}

func (s *RecipeTrainDetailView) GetImage() *string {
	return s.Image
}

func (s *RecipeTrainDetailView) GetInferenceImage() *string {
	return s.InferenceImage
}

func (s *RecipeTrainDetailView) GetInferenceParamsJson() map[string]interface{} {
	return s.InferenceParamsJson
}

func (s *RecipeTrainDetailView) GetInferenceResource() *RecipeResourceView {
	return s.InferenceResource
}

func (s *RecipeTrainDetailView) GetIsDefaultDetail() *bool {
	return s.IsDefaultDetail
}

func (s *RecipeTrainDetailView) GetModel() *string {
	return s.Model
}

func (s *RecipeTrainDetailView) GetRenderer() *string {
	return s.Renderer
}

func (s *RecipeTrainDetailView) GetRuntimeMinutes() *int32 {
	return s.RuntimeMinutes
}

func (s *RecipeTrainDetailView) GetSaveIntervalStepsDefault() *int32 {
	return s.SaveIntervalStepsDefault
}

func (s *RecipeTrainDetailView) GetTrainResource() *RecipeResourceView {
	return s.TrainResource
}

func (s *RecipeTrainDetailView) GetTrainerMode() *string {
	return s.TrainerMode
}

func (s *RecipeTrainDetailView) GetTrainingParamsJson() map[string]interface{} {
	return s.TrainingParamsJson
}

func (s *RecipeTrainDetailView) SetCommand(v string) *RecipeTrainDetailView {
	s.Command = &v
	return s
}

func (s *RecipeTrainDetailView) SetDetailId(v int64) *RecipeTrainDetailView {
	s.DetailId = &v
	return s
}

func (s *RecipeTrainDetailView) SetEnvs(v map[string]*string) *RecipeTrainDetailView {
	s.Envs = v
	return s
}

func (s *RecipeTrainDetailView) SetImage(v string) *RecipeTrainDetailView {
	s.Image = &v
	return s
}

func (s *RecipeTrainDetailView) SetInferenceImage(v string) *RecipeTrainDetailView {
	s.InferenceImage = &v
	return s
}

func (s *RecipeTrainDetailView) SetInferenceParamsJson(v map[string]interface{}) *RecipeTrainDetailView {
	s.InferenceParamsJson = v
	return s
}

func (s *RecipeTrainDetailView) SetInferenceResource(v *RecipeResourceView) *RecipeTrainDetailView {
	s.InferenceResource = v
	return s
}

func (s *RecipeTrainDetailView) SetIsDefaultDetail(v bool) *RecipeTrainDetailView {
	s.IsDefaultDetail = &v
	return s
}

func (s *RecipeTrainDetailView) SetModel(v string) *RecipeTrainDetailView {
	s.Model = &v
	return s
}

func (s *RecipeTrainDetailView) SetRenderer(v string) *RecipeTrainDetailView {
	s.Renderer = &v
	return s
}

func (s *RecipeTrainDetailView) SetRuntimeMinutes(v int32) *RecipeTrainDetailView {
	s.RuntimeMinutes = &v
	return s
}

func (s *RecipeTrainDetailView) SetSaveIntervalStepsDefault(v int32) *RecipeTrainDetailView {
	s.SaveIntervalStepsDefault = &v
	return s
}

func (s *RecipeTrainDetailView) SetTrainResource(v *RecipeResourceView) *RecipeTrainDetailView {
	s.TrainResource = v
	return s
}

func (s *RecipeTrainDetailView) SetTrainerMode(v string) *RecipeTrainDetailView {
	s.TrainerMode = &v
	return s
}

func (s *RecipeTrainDetailView) SetTrainingParamsJson(v map[string]interface{}) *RecipeTrainDetailView {
	s.TrainingParamsJson = v
	return s
}

func (s *RecipeTrainDetailView) Validate() error {
	if s.InferenceResource != nil {
		if err := s.InferenceResource.Validate(); err != nil {
			return err
		}
	}
	if s.TrainResource != nil {
		if err := s.TrainResource.Validate(); err != nil {
			return err
		}
	}
	return nil
}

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
	// The training startup command.
	//
	// example:
	//
	// python -m verl.trainer.main_ppo
	Command *string `json:"Command,omitempty" xml:"Command,omitempty"`
	// The ID of the training child table row, which is always the specifically parsed row.
	//
	// example:
	//
	// 2001
	DetailId *int64 `json:"DetailId,omitempty" xml:"DetailId,omitempty"`
	// The template environment variables of the training child table, in map<string,string> format. The values are fully echoed without masking, so credentials must not be stored in the template. An empty value indicates that the template does not set environment variables. When a job is created, these variables are merged with the requested Envs by key, and the requested values take precedence for identical keys.
	//
	// example:
	//
	// {"PYTHONPATH":"/workspace/verl"}
	Envs map[string]*string `json:"Envs,omitempty" xml:"Envs,omitempty"`
	// The training image with a fixed digest.
	//
	// example:
	//
	// registry.example.com/rls/verl@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
	Image *string `json:"Image,omitempty" xml:"Image,omitempty"`
	// The inference-side rollout image with a fixed digest. This image is consumed by created jobs only when TrainerMode is set to SeparateAsync. An empty value indicates that the template does not provide an inference-side image.
	//
	// example:
	//
	// registry.example.com/rls/sglang@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
	InferenceImage *string `json:"InferenceImage,omitempty" xml:"InferenceImage,omitempty"`
	// The default parameter layer of the inference-side framework, which echoes the original JSON object. This layer participates in merging and overrides TrainingParamsJson only when TrainerMode is set to SeparateAsync. In other modes, it is echoed but does not take effect.
	//
	// example:
	//
	// {"actor_rollout_ref.rollout.name":"sglang","trainer.disaggregated.enable":true}
	InferenceParamsJson map[string]interface{} `json:"InferenceParamsJson,omitempty" xml:"InferenceParamsJson,omitempty"`
	// The parsed inference-side resource pool of the inference type. This pool is consumed by created jobs only when TrainerMode is set to SeparateAsync. An empty value indicates that the template does not provide inference-side resources.
	InferenceResource *RecipeResourceView `json:"InferenceResource,omitempty" xml:"InferenceResource,omitempty"`
	// Specifies whether the training child table is explicitly published by the platform as a shared default. The parsing process first checks the default of the current workspace, and then falls back to the public default published by official presets. A value of false indicates a private detail. Details in other empty workspaces are not automatically used as public defaults. Inheritance still requires RAM permissions for the current workspace.
	//
	// example:
	//
	// false
	IsDefaultDetail *bool `json:"IsDefaultDetail,omitempty" xml:"IsDefaultDetail,omitempty"`
	// The name of the model to which the child table belongs.
	//
	// example:
	//
	// qwen
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// The configuration renderer. Valid value: hydra.
	//
	// example:
	//
	// hydra
	Renderer *string `json:"Renderer,omitempty" xml:"Renderer,omitempty"`
	// The estimated runtime in minutes. A value of 0 indicates that the template does not specify a runtime, and no upper limit is set for the job runtime.
	//
	// example:
	//
	// 120
	RuntimeMinutes *int32 `json:"RuntimeMinutes,omitempty" xml:"RuntimeMinutes,omitempty"`
	// The default checkpoint save interval in steps. A value of -1 indicates that checkpoints are not saved.
	//
	// example:
	//
	// 10
	SaveIntervalStepsDefault *int32 `json:"SaveIntervalStepsDefault,omitempty" xml:"SaveIntervalStepsDefault,omitempty"`
	// The parsed training-side resource pool.
	TrainResource *RecipeResourceView `json:"TrainResource,omitempty" xml:"TrainResource,omitempty"`
	// The training and inference execution mode. Valid values: Sync, ColocateAsync, and SeparateAsync.
	//
	// example:
	//
	// Sync
	TrainerMode *string `json:"TrainerMode,omitempty" xml:"TrainerMode,omitempty"`
	// The default parameter layer of the training-side framework, which echoes the original JSON object.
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

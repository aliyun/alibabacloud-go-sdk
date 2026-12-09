// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRecipeTrainDetail interface {
	dara.Model
	String() string
	GoString() string
	SetCommand(v string) *RecipeTrainDetail
	GetCommand() *string
	SetEnvs(v map[string]*string) *RecipeTrainDetail
	GetEnvs() map[string]*string
	SetImage(v string) *RecipeTrainDetail
	GetImage() *string
	SetInferenceImage(v string) *RecipeTrainDetail
	GetInferenceImage() *string
	SetInferenceParamsJson(v map[string]interface{}) *RecipeTrainDetail
	GetInferenceParamsJson() map[string]interface{}
	SetInferenceResource(v *RecipeResource) *RecipeTrainDetail
	GetInferenceResource() *RecipeResource
	SetInferenceResourceId(v int64) *RecipeTrainDetail
	GetInferenceResourceId() *int64
	SetIsDefaultDetail(v bool) *RecipeTrainDetail
	GetIsDefaultDetail() *bool
	SetModel(v string) *RecipeTrainDetail
	GetModel() *string
	SetRenderer(v string) *RecipeTrainDetail
	GetRenderer() *string
	SetRuntimeMinutes(v int32) *RecipeTrainDetail
	GetRuntimeMinutes() *int32
	SetSaveIntervalStepsDefault(v int32) *RecipeTrainDetail
	GetSaveIntervalStepsDefault() *int32
	SetTrainResource(v *RecipeResource) *RecipeTrainDetail
	GetTrainResource() *RecipeResource
	SetTrainResourceId(v int64) *RecipeTrainDetail
	GetTrainResourceId() *int64
	SetTrainerMode(v string) *RecipeTrainDetail
	GetTrainerMode() *string
	SetTrainingParamsJson(v map[string]interface{}) *RecipeTrainDetail
	GetTrainingParamsJson() map[string]interface{}
}

type RecipeTrainDetail struct {
	// The training startup command in argv format. This parameter is optional. If left empty, the template does not specify a command, and the command is provided by pai.entrypoint in TrainingConfig or the string-type pai.entrypoint in TrainingParamsJson (module format) when the job is created. If all are missing, the job creation returns a 400 error: configuration.pai.entrypoint: nonempty argv required. When specified, it serves as the source of pai.entrypoint for the job. However, the string-type pai.entrypoint at the parameter level takes precedence (module format). In this case, the Command is stored but does not take effect. Templates in module format should be left empty instead of being filled with a placeholder command that is never executed.
	//
	// example:
	//
	// python -m verl.trainer.main_ppo
	Command *string `json:"Command,omitempty" xml:"Command,omitempty"`
	// The template environment variables, in map<string,string> format. When a job is created, these variables are merged with the Envs in the request by key. If a key exists in both, the value in the request takes precedence. Credentials are prohibited. Names starting with _PAI_PRIVATE_ENV_ are rejected. Both the default value and an empty object indicate that the template does not set environment variables. Names reserved by the platform, such as HF_HOME, TMPDIR, and prefixes starting with RLS_, are not blocked during creation but are rejected during job creation.
	//
	// example:
	//
	// {"PYTHONPATH":"/workspace/verl"}
	Envs map[string]*string `json:"Envs,omitempty" xml:"Envs,omitempty"`
	// The training image. This parameter is optional. If left empty, the template does not specify an image, and the image is provided by JobSpecs[].Image when the job is created. If both are missing, the job creation returns a 400 error: JobSpecs.Image: must not be blank. When specified, the image must be pinned to a sha256 digest (name@sha256:<64-character hexadecimal>) or an explicit tag (name:tag). Bare image names with an implicit :latest tag are rejected.
	//
	// example:
	//
	// registry.example.com/rls/verl@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
	Image *string `json:"Image,omitempty" xml:"Image,omitempty"`
	// The inference-side rollout image. When specified, it must be pinned to a sha256 digest (name@sha256:<64-character hexadecimal>) or an explicit tag (name:tag). This image is consumed only when TrainerMode is set to DisaggregateAsync to build the rollout pool. In other modes, it is stored but does not take effect.
	//
	// example:
	//
	// registry.example.com/rls/sglang@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
	InferenceImage *string `json:"InferenceImage,omitempty" xml:"InferenceImage,omitempty"`
	// The default parameter layer for the inference-side framework, represented as a raw JSON object. It always participates in merging in all Train modes, although the rollout pool itself is built only in DisaggregateAsync mode. Keys with the same name override those in TrainingParamsJson, which is consistent with the priority of TrainingConfig < RolloutConfig on the request side. In other modes, it is stored but does not take effect.
	//
	// example:
	//
	// {"actor_rollout_ref.rollout.name":"sglang","trainer.disaggregated.enable":true,"trainer.disaggregated.mode":"full","trainer.train_mode":"rl_training"}
	InferenceParamsJson map[string]interface{} `json:"InferenceParamsJson,omitempty" xml:"InferenceParamsJson,omitempty"`
	// The inference-side inline resource pool. You must specify either this parameter or InferenceResourceId. The resource must be of the inference type and is consumed only when TrainerMode is set to SeparateAsync. The specification shape is consistent with the training side, where pod_count in Specs represents the number of rollout replicas. It must not contain quota_id, as the quota is provided by CreateRLJob.ResourceId. When referencing an existing pool, the workspace scope and read permissions of the source Recipe must be met.
	InferenceResource *RecipeResource `json:"InferenceResource,omitempty" xml:"InferenceResource,omitempty"`
	// The ID of the referenced existing inference-side resource pool row. You must specify either this parameter or InferenceResource. This parameter is consumed only when TrainerMode is set to SeparateAsync. If the ID does not exist, a Recipe.InvalidParameter (400) error is returned, and the original resource type validation is maintained. The row must be reachable from the source Recipe of the current tenant and workspace or a public official source Recipe, and must pass both the current paidlc:CreateRecipe and the source paidlc:GetRecipe authentication. Any readable source for the same row is sufficient, and SourceRecipeId is not required.
	//
	// example:
	//
	// 1002
	InferenceResourceId *int64 `json:"InferenceResourceId,omitempty" xml:"InferenceResourceId,omitempty"`
	// Only platform callers can set this parameter to true, and they must still pass RAM authentication for the current WorkspaceId. Defaults published by custom recipes are limited to their respective workspaces. Defaults published by official presets are not bound to a user workspace and serve as a public official fallback. The inheritance mechanism first checks the default of the current workspace and then falls back to the public official default. If set to false, the record acts as a regular detail and does not participate in default inheritance. However, it can still be referenced by ID after passing read authentication for the source Recipe. Details in other empty workspaces are not automatically made public.
	//
	// example:
	//
	// false
	IsDefaultDetail *bool `json:"IsDefaultDetail,omitempty" xml:"IsDefaultDetail,omitempty"`
	// The name of the model to which the child table belongs. If left empty, the Model of the main row is inherited.
	//
	// example:
	//
	// qwen
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// The configuration renderer. Valid values: hydra. In the first phase, only hydra is implemented. If left empty, the default value is used.
	//
	// example:
	//
	// hydra
	Renderer *string `json:"Renderer,omitempty" xml:"Renderer,omitempty"`
	// The estimated runtime in minutes. The value must be greater than or equal to 0. Both 0 and the default value indicate that the template does not specify a runtime, and no upper limit is set for the job runtime. The platform does not provide a default value.
	//
	// example:
	//
	// 120
	RuntimeMinutes *int32 `json:"RuntimeMinutes,omitempty" xml:"RuntimeMinutes,omitempty"`
	// The default checkpoint save interval in steps. The value must be greater than or equal to -1. A value of -1 indicates that checkpoints are not saved.
	//
	// example:
	//
	// 10
	SaveIntervalStepsDefault *int32 `json:"SaveIntervalStepsDefault,omitempty" xml:"SaveIntervalStepsDefault,omitempty"`
	// The training-side inline resource pool. You must specify either this parameter or TrainResourceId. The inline resource must be of the train type. When referencing an existing pool, the workspace scope and read permissions of the source Recipe must be met.
	TrainResource *RecipeResource `json:"TrainResource,omitempty" xml:"TrainResource,omitempty"`
	// The ID of the referenced existing training-side resource pool row. You must specify either this parameter or TrainResource. If the ID does not exist, a Recipe.InvalidParameter (400) error is returned, and the original resource type validation is maintained. The row must be reachable from the source Recipe of the current tenant and workspace or a public official source Recipe, and must pass both the current paidlc:CreateRecipe and the source paidlc:GetRecipe authentication. Any readable source for the same row is sufficient, and SourceRecipeId is not required.
	//
	// example:
	//
	// 1001
	TrainResourceId *int64 `json:"TrainResourceId,omitempty" xml:"TrainResourceId,omitempty"`
	// The training and inference execution mode. Valid values: ColocateSync and DisaggregateAsync. The legacy spellings Sync and ColocateAsync are normalized to ColocateSync, and SeparateAsync is normalized to DisaggregateAsync. For DisaggregateAsync, the rollout side is provided by InferenceImage and InferenceResource. This parameter is not mandatory when creating a template. If missing, it is attributed to RecipeId or JobSpecs based on actionability during job creation. This parameter is specified by the caller and is not overridden by the platform.
	//
	// example:
	//
	// ColocateSync
	TrainerMode *string `json:"TrainerMode,omitempty" xml:"TrainerMode,omitempty"`
	// The default parameter layer for the training-side framework, represented as a raw JSON object. As a default value layer, reserved key validation is not performed during creation. When specified, it must be a valid JSON object. If it does not contain paths and experiment names, the job creation request must provide these keys.
	//
	// example:
	//
	// {"algorithm.adv_estimator":"gae","data.train_files":["/mnt/input/gsm8k/train.parquet"]}
	TrainingParamsJson map[string]interface{} `json:"TrainingParamsJson,omitempty" xml:"TrainingParamsJson,omitempty"`
}

func (s RecipeTrainDetail) String() string {
	return dara.Prettify(s)
}

func (s RecipeTrainDetail) GoString() string {
	return s.String()
}

func (s *RecipeTrainDetail) GetCommand() *string {
	return s.Command
}

func (s *RecipeTrainDetail) GetEnvs() map[string]*string {
	return s.Envs
}

func (s *RecipeTrainDetail) GetImage() *string {
	return s.Image
}

func (s *RecipeTrainDetail) GetInferenceImage() *string {
	return s.InferenceImage
}

func (s *RecipeTrainDetail) GetInferenceParamsJson() map[string]interface{} {
	return s.InferenceParamsJson
}

func (s *RecipeTrainDetail) GetInferenceResource() *RecipeResource {
	return s.InferenceResource
}

func (s *RecipeTrainDetail) GetInferenceResourceId() *int64 {
	return s.InferenceResourceId
}

func (s *RecipeTrainDetail) GetIsDefaultDetail() *bool {
	return s.IsDefaultDetail
}

func (s *RecipeTrainDetail) GetModel() *string {
	return s.Model
}

func (s *RecipeTrainDetail) GetRenderer() *string {
	return s.Renderer
}

func (s *RecipeTrainDetail) GetRuntimeMinutes() *int32 {
	return s.RuntimeMinutes
}

func (s *RecipeTrainDetail) GetSaveIntervalStepsDefault() *int32 {
	return s.SaveIntervalStepsDefault
}

func (s *RecipeTrainDetail) GetTrainResource() *RecipeResource {
	return s.TrainResource
}

func (s *RecipeTrainDetail) GetTrainResourceId() *int64 {
	return s.TrainResourceId
}

func (s *RecipeTrainDetail) GetTrainerMode() *string {
	return s.TrainerMode
}

func (s *RecipeTrainDetail) GetTrainingParamsJson() map[string]interface{} {
	return s.TrainingParamsJson
}

func (s *RecipeTrainDetail) SetCommand(v string) *RecipeTrainDetail {
	s.Command = &v
	return s
}

func (s *RecipeTrainDetail) SetEnvs(v map[string]*string) *RecipeTrainDetail {
	s.Envs = v
	return s
}

func (s *RecipeTrainDetail) SetImage(v string) *RecipeTrainDetail {
	s.Image = &v
	return s
}

func (s *RecipeTrainDetail) SetInferenceImage(v string) *RecipeTrainDetail {
	s.InferenceImage = &v
	return s
}

func (s *RecipeTrainDetail) SetInferenceParamsJson(v map[string]interface{}) *RecipeTrainDetail {
	s.InferenceParamsJson = v
	return s
}

func (s *RecipeTrainDetail) SetInferenceResource(v *RecipeResource) *RecipeTrainDetail {
	s.InferenceResource = v
	return s
}

func (s *RecipeTrainDetail) SetInferenceResourceId(v int64) *RecipeTrainDetail {
	s.InferenceResourceId = &v
	return s
}

func (s *RecipeTrainDetail) SetIsDefaultDetail(v bool) *RecipeTrainDetail {
	s.IsDefaultDetail = &v
	return s
}

func (s *RecipeTrainDetail) SetModel(v string) *RecipeTrainDetail {
	s.Model = &v
	return s
}

func (s *RecipeTrainDetail) SetRenderer(v string) *RecipeTrainDetail {
	s.Renderer = &v
	return s
}

func (s *RecipeTrainDetail) SetRuntimeMinutes(v int32) *RecipeTrainDetail {
	s.RuntimeMinutes = &v
	return s
}

func (s *RecipeTrainDetail) SetSaveIntervalStepsDefault(v int32) *RecipeTrainDetail {
	s.SaveIntervalStepsDefault = &v
	return s
}

func (s *RecipeTrainDetail) SetTrainResource(v *RecipeResource) *RecipeTrainDetail {
	s.TrainResource = v
	return s
}

func (s *RecipeTrainDetail) SetTrainResourceId(v int64) *RecipeTrainDetail {
	s.TrainResourceId = &v
	return s
}

func (s *RecipeTrainDetail) SetTrainerMode(v string) *RecipeTrainDetail {
	s.TrainerMode = &v
	return s
}

func (s *RecipeTrainDetail) SetTrainingParamsJson(v map[string]interface{}) *RecipeTrainDetail {
	s.TrainingParamsJson = v
	return s
}

func (s *RecipeTrainDetail) Validate() error {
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

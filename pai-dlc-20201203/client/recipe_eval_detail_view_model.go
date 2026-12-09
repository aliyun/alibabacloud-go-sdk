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
	// The startup command for evaluation.
	//
	// example:
	//
	// python -m verl.trainer.main_ppo val_only=true
	Command *string `json:"Command,omitempty" xml:"Command,omitempty"`
	// The ID of the evaluation child table row, which always represents a specifically parsed row.
	//
	// example:
	//
	// 3001
	DetailId *int64 `json:"DetailId,omitempty" xml:"DetailId,omitempty"`
	// The template environment variables of the evaluation child table. The data type is map<string,string>. The values are fully returned without masking. Therefore, do not store credentials in the template. Jobs with Mode=Eval use the values from this child table, which are independent of the training child table.
	//
	// example:
	//
	// {"PYTHONPATH":"/opt/eval/verl"}
	Envs map[string]*string `json:"Envs,omitempty" xml:"Envs,omitempty"`
	// The evaluation image with a fixed digest.
	//
	// example:
	//
	// registry.example.com/rls/verl@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
	Image *string `json:"Image,omitempty" xml:"Image,omitempty"`
	// Specifies whether the child table is explicitly published by the platform as a shared default evaluation child table. The parsing process first queries the default of the current workspace, and then falls back to the public default officially preset and published. A value of false indicates a private detail. Details in other empty workspaces are not automatically used as the public default. Inheritance still requires Resource Access Management (RAM) permissions for the current workspace.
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
	// The default parameter layer of the framework, which returns the original JSON object.
	//
	// example:
	//
	// {"data.val_files":["/mnt/input/gsm8k/test.parquet"]}
	ParamsJson map[string]interface{} `json:"ParamsJson,omitempty" xml:"ParamsJson,omitempty"`
	// The configuration renderer. Valid value: hydra.
	//
	// example:
	//
	// hydra
	Renderer *string `json:"Renderer,omitempty" xml:"Renderer,omitempty"`
	// The parsed evaluation resource pool.
	Resource *RecipeResourceView `json:"Resource,omitempty" xml:"Resource,omitempty"`
	// The estimated runtime in minutes. A value of 0 indicates that the template does not specify a limit, and no upper limit is set for the job runtime.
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

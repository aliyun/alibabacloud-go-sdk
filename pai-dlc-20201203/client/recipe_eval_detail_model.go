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
	// The evaluation startup command in argv format. This parameter is optional. If left empty, the template does not specify a command, and the caller must provide it when creating a job. The string-type pai.entrypoint at the parameter level takes precedence over this field. In this case, the Command is stored but does not take effect.
	//
	// example:
	//
	// python -m verl.trainer.main_ppo val_only=true
	Command *string `json:"Command,omitempty" xml:"Command,omitempty"`
	// The template environment variables in map<string,string> format. Evaluation jobs use the values from this child table, which are independent of the training child table because the images on both sides are different. When creating a job, these variables are merged with the Envs in the request by key. If a key exists in both, the value in the request takes precedence. Credentials are not allowed. Names starting with _PAI_PRIVATE_ENV_ are rejected.
	//
	// example:
	//
	// {"PYTHONPATH":"/opt/eval/verl"}
	Envs map[string]*string `json:"Envs,omitempty" xml:"Envs,omitempty"`
	// The evaluation image. This parameter is optional. If left empty, the template does not specify an image, and the caller must provide it when creating a job. If specified, it must be pinned to a SHA-256 digest (name@sha256:<64-bit hexadecimal>) or an explicit tag (name:tag). Bare image names with an implicit :latest tag are rejected.
	//
	// example:
	//
	// registry.example.com/rls/verl@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
	Image *string `json:"Image,omitempty" xml:"Image,omitempty"`
	// Only platform callers can set this parameter to true, and they must still pass RAM authentication for the current WorkspaceId. Custom-published defaults are restricted to their workspace. Official preset-published defaults are not bound to a user workspace and serve as a public official fallback. Inheritance first queries the default of the current workspace and then falls back to the public official default. A value of false indicates a normal detail that does not participate in default inheritance, but it can still be referenced by ID after passing the read authentication of the source Recipe. Details in other empty workspaces are not automatically made public.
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
	// The framework default parameter layer as a raw JSON object. It serves as the default value layer. Reserved key validation is not performed during creation. If specified, it must be valid JSON.
	//
	// example:
	//
	// {"data.val_files":["/mnt/input/gsm8k/test.parquet"]}
	ParamsJson map[string]interface{} `json:"ParamsJson,omitempty" xml:"ParamsJson,omitempty"`
	// The configuration renderer. Valid values: hydra. Only hydra is implemented in the first phase. If left empty, the default value is used.
	//
	// example:
	//
	// hydra
	Renderer *string `json:"Renderer,omitempty" xml:"Renderer,omitempty"`
	// The inline resource pool. This parameter and ResourceId are mutually exclusive. The inline resource must be of the eval type. When referencing an existing pool, the workspace scope and read permissions of the source Recipe must be met.
	Resource *RecipeResource `json:"Resource,omitempty" xml:"Resource,omitempty"`
	// The ID of the existing evaluation resource pool row to reference. This parameter and Resource are mutually exclusive. If the ID does not exist, Recipe.InvalidParameter (400) is returned, and the original resource type validation is retained. The row must be reachable from the source Recipe of the current tenant and workspace or a public official source Recipe, and must pass the current paidlc:CreateRecipe and source paidlc:GetRecipe authentication. Any readable source for the same row is sufficient, and SourceRecipeId is not required.
	//
	// example:
	//
	// 1002
	ResourceId *int64 `json:"ResourceId,omitempty" xml:"ResourceId,omitempty"`
	// The estimated runtime duration in minutes. The value must be greater than or equal to 0. A value of 0 or the default value indicates that the template does not specify a duration, and no upper limit is set for the job runtime. No platform default value is applied.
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

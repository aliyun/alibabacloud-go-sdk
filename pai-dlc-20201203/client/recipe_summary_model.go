// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRecipeSummary interface {
	dara.Model
	String() string
	GoString() string
	SetAlgorithmLabel(v []*string) *RecipeSummary
	GetAlgorithmLabel() []*string
	SetCreator(v string) *RecipeSummary
	GetCreator() *string
	SetDescription(v string) *RecipeSummary
	GetDescription() *string
	SetGmtCreateTime(v string) *RecipeSummary
	GetGmtCreateTime() *string
	SetGmtModifyTime(v string) *RecipeSummary
	GetGmtModifyTime() *string
	SetIsDefaultRecipe(v bool) *RecipeSummary
	GetIsDefaultRecipe() *bool
	SetModel(v string) *RecipeSummary
	GetModel() *string
	SetName(v string) *RecipeSummary
	GetName() *string
	SetOwnerType(v string) *RecipeSummary
	GetOwnerType() *string
	SetRecipeId(v string) *RecipeSummary
	GetRecipeId() *string
	SetRecipeType(v []*string) *RecipeSummary
	GetRecipeType() []*string
	SetSource(v string) *RecipeSummary
	GetSource() *string
	SetWorkspaceId(v string) *RecipeSummary
	GetWorkspaceId() *string
}

type RecipeSummary struct {
	// The list of algorithm labels.
	//
	// example:
	//
	// ["grpo"]
	AlgorithmLabel []*string `json:"AlgorithmLabel,omitempty" xml:"AlgorithmLabel,omitempty" type:"Repeated"`
	// The ID of the creator. This ID is used for auditing and Owner=mine filtering, and is not used as a basis for permissions.
	//
	// example:
	//
	// 123456789
	Creator *string `json:"Creator,omitempty" xml:"Creator,omitempty"`
	// The recipe description.
	//
	// example:
	//
	// GRPO training recipe for Qwen2.5-7B-Instruct
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The creation time in UTC RFC 3339 format.
	//
	// example:
	//
	// 2026-09-08T07:00:00Z
	GmtCreateTime *string `json:"GmtCreateTime,omitempty" xml:"GmtCreateTime,omitempty"`
	// The update time in UTC RFC 3339 format.
	//
	// example:
	//
	// 2026-09-08T09:30:00Z
	GmtModifyTime *string `json:"GmtModifyTime,omitempty" xml:"GmtModifyTime,omitempty"`
	// The default recipe indicator. The list can return both the default recipe for the current workspace and the public official default recipe. Job parsing prioritizes the default recipe of the current workspace and falls back to the public official default if no match is found. All read operations still require RAM authentication in the current workspace. Other empty workspace records are not made public due to the default flag.
	//
	// example:
	//
	// false
	IsDefaultRecipe *bool `json:"IsDefaultRecipe,omitempty" xml:"IsDefaultRecipe,omitempty"`
	// The name of the associated model.
	//
	// example:
	//
	// qwen
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// The recipe name.
	//
	// example:
	//
	// qwen-grpo
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The owner type derived from the source. Valid values: platform and user. A recipe is considered a public official preset only when Source is preset, OwnerType is platform, and the persistent WorkspaceId is empty. The presence of OwnerType or an empty workspace alone is not sufficient to make the record public.
	//
	// example:
	//
	// user
	OwnerType *string `json:"OwnerType,omitempty" xml:"OwnerType,omitempty"`
	// The recipe ID. This field is always returned.
	//
	// example:
	//
	// recipe-20260908-qwen-grpo
	RecipeId *string `json:"RecipeId,omitempty" xml:"RecipeId,omitempty"`
	// The list of recipe types. Valid values: train and eval. ["train"] indicates training, ["eval"] indicates independent evaluation, and ["train","eval"] indicates both.
	//
	// example:
	//
	// ["train"]
	RecipeType []*string `json:"RecipeType,omitempty" xml:"RecipeType,omitempty" type:"Repeated"`
	// The source. Valid values: preset (platform preset) and custom (user-created).
	//
	// example:
	//
	// custom
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The persistent workspace. For custom recipes, the actual workspace ID is returned. For public official preset recipes, an empty string is returned. Public official preset recipes must meet the following conditions simultaneously: Source is preset, OwnerType is platform, and WorkspaceId is empty. Other empty workspace records are not made public. When accessing official items, the RAM permissions of the current request workspace are used.
	//
	// example:
	//
	// ws-20210126170216-mtl37ge7gkvdz
	WorkspaceId *string `json:"WorkspaceId,omitempty" xml:"WorkspaceId,omitempty"`
}

func (s RecipeSummary) String() string {
	return dara.Prettify(s)
}

func (s RecipeSummary) GoString() string {
	return s.String()
}

func (s *RecipeSummary) GetAlgorithmLabel() []*string {
	return s.AlgorithmLabel
}

func (s *RecipeSummary) GetCreator() *string {
	return s.Creator
}

func (s *RecipeSummary) GetDescription() *string {
	return s.Description
}

func (s *RecipeSummary) GetGmtCreateTime() *string {
	return s.GmtCreateTime
}

func (s *RecipeSummary) GetGmtModifyTime() *string {
	return s.GmtModifyTime
}

func (s *RecipeSummary) GetIsDefaultRecipe() *bool {
	return s.IsDefaultRecipe
}

func (s *RecipeSummary) GetModel() *string {
	return s.Model
}

func (s *RecipeSummary) GetName() *string {
	return s.Name
}

func (s *RecipeSummary) GetOwnerType() *string {
	return s.OwnerType
}

func (s *RecipeSummary) GetRecipeId() *string {
	return s.RecipeId
}

func (s *RecipeSummary) GetRecipeType() []*string {
	return s.RecipeType
}

func (s *RecipeSummary) GetSource() *string {
	return s.Source
}

func (s *RecipeSummary) GetWorkspaceId() *string {
	return s.WorkspaceId
}

func (s *RecipeSummary) SetAlgorithmLabel(v []*string) *RecipeSummary {
	s.AlgorithmLabel = v
	return s
}

func (s *RecipeSummary) SetCreator(v string) *RecipeSummary {
	s.Creator = &v
	return s
}

func (s *RecipeSummary) SetDescription(v string) *RecipeSummary {
	s.Description = &v
	return s
}

func (s *RecipeSummary) SetGmtCreateTime(v string) *RecipeSummary {
	s.GmtCreateTime = &v
	return s
}

func (s *RecipeSummary) SetGmtModifyTime(v string) *RecipeSummary {
	s.GmtModifyTime = &v
	return s
}

func (s *RecipeSummary) SetIsDefaultRecipe(v bool) *RecipeSummary {
	s.IsDefaultRecipe = &v
	return s
}

func (s *RecipeSummary) SetModel(v string) *RecipeSummary {
	s.Model = &v
	return s
}

func (s *RecipeSummary) SetName(v string) *RecipeSummary {
	s.Name = &v
	return s
}

func (s *RecipeSummary) SetOwnerType(v string) *RecipeSummary {
	s.OwnerType = &v
	return s
}

func (s *RecipeSummary) SetRecipeId(v string) *RecipeSummary {
	s.RecipeId = &v
	return s
}

func (s *RecipeSummary) SetRecipeType(v []*string) *RecipeSummary {
	s.RecipeType = v
	return s
}

func (s *RecipeSummary) SetSource(v string) *RecipeSummary {
	s.Source = &v
	return s
}

func (s *RecipeSummary) SetWorkspaceId(v string) *RecipeSummary {
	s.WorkspaceId = &v
	return s
}

func (s *RecipeSummary) Validate() error {
	return dara.Validate(s)
}

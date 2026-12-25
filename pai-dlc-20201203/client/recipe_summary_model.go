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
	// 算法标签列表
	//
	// example:
	//
	// ["grpo"]
	AlgorithmLabel []*string `json:"AlgorithmLabel,omitempty" xml:"AlgorithmLabel,omitempty" type:"Repeated"`
	// 创建者用户 ID，用于审计及 Owner=mine 过滤，不作为权限依据。
	//
	// example:
	//
	// 123456789
	Creator *string `json:"Creator,omitempty" xml:"Creator,omitempty"`
	// Recipe 描述
	//
	// example:
	//
	// GRPO training recipe for Qwen2.5-7B-Instruct
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// 创建时间（UTC RFC 3339）
	//
	// example:
	//
	// 2026-09-08T07:00:00Z
	GmtCreateTime *string `json:"GmtCreateTime,omitempty" xml:"GmtCreateTime,omitempty"`
	// 修改时间（UTC RFC 3339）
	//
	// example:
	//
	// 2026-09-08T09:30:00Z
	GmtModifyTime *string `json:"GmtModifyTime,omitempty" xml:"GmtModifyTime,omitempty"`
	// 模型默认标记；列表可同时返回当前工作空间默认和公共官方默认。作业解析先使用当前工作空间默认，无匹配项再回退公共官方默认；所有读取仍须通过当前操作空间的 RAM 鉴权，其他空空间记录不因默认标记而公开。
	//
	// example:
	//
	// false
	IsDefaultRecipe *bool `json:"IsDefaultRecipe,omitempty" xml:"IsDefaultRecipe,omitempty"`
	// 所属模型名
	//
	// example:
	//
	// qwen
	Model *string `json:"Model,omitempty" xml:"Model,omitempty"`
	// Recipe 名称
	//
	// example:
	//
	// qwen-grpo
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// 由 Source 推导（preset→platform，custom→user）。只有 Source=preset、OwnerType=platform 且持久化 WorkspaceId 为空共同满足时才是公共官方预置；OwnerType 或空空间单独出现都不足以公开记录。
	//
	// example:
	//
	// user
	OwnerType *string `json:"OwnerType,omitempty" xml:"OwnerType,omitempty"`
	// Recipe ID（恒返回）
	//
	// example:
	//
	// recipe-20260908-qwen-grpo
	RecipeId *string `json:"RecipeId,omitempty" xml:"RecipeId,omitempty"`
	// Recipe 类型元素列表，取值 train / eval；["train"] 训练、["eval"] 独立评测、["train","eval"] 两者兼具
	//
	// example:
	//
	// ["train"]
	RecipeType []*string `json:"RecipeType,omitempty" xml:"RecipeType,omitempty" type:"Repeated"`
	// 来源，取值：preset（平台预置）/ custom（用户创建）
	//
	// example:
	//
	// custom
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// 持久化归属空间：custom 返回实际工作空间，公共官方预置返回空字符串。公共官方预置须同时满足 Source=preset、OwnerType=platform、WorkspaceId 为空；其他空空间记录不会公开。访问官方项时使用当前请求空间的 RAM 权限。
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

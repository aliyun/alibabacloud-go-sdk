// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitStoryboardMaterialGenerateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGenerateType(v string) *SubmitStoryboardMaterialGenerateRequest
	GetGenerateType() *string
	SetMaterialIds(v string) *SubmitStoryboardMaterialGenerateRequest
	GetMaterialIds() *string
	SetStoryboardId(v string) *SubmitStoryboardMaterialGenerateRequest
	GetStoryboardId() *string
}

type SubmitStoryboardMaterialGenerateRequest struct {
	// The generation type.
	//
	// example:
	//
	// generateType
	GenerateType *string `json:"GenerateType,omitempty" xml:"GenerateType,omitempty"`
	// The list of target material IDs in the form of a JSON array string. All specified IDs must exist in the materials[] array of the storyboard. Only materials whose sourceType is ai_generated and that have a description or prompt can be submitted. Materials of the asset type are rejected. The operation is idempotent per object: materials that are already being generated are not resubmitted.
	//
	// example:
	//
	// "[\"mat_001\",\"mat_002\"]"
	MaterialIds *string `json:"MaterialIds,omitempty" xml:"MaterialIds,omitempty"`
	// The storyboard ID.
	//
	// example:
	//
	// xxx134xxx
	StoryboardId *string `json:"StoryboardId,omitempty" xml:"StoryboardId,omitempty"`
}

func (s SubmitStoryboardMaterialGenerateRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitStoryboardMaterialGenerateRequest) GoString() string {
	return s.String()
}

func (s *SubmitStoryboardMaterialGenerateRequest) GetGenerateType() *string {
	return s.GenerateType
}

func (s *SubmitStoryboardMaterialGenerateRequest) GetMaterialIds() *string {
	return s.MaterialIds
}

func (s *SubmitStoryboardMaterialGenerateRequest) GetStoryboardId() *string {
	return s.StoryboardId
}

func (s *SubmitStoryboardMaterialGenerateRequest) SetGenerateType(v string) *SubmitStoryboardMaterialGenerateRequest {
	s.GenerateType = &v
	return s
}

func (s *SubmitStoryboardMaterialGenerateRequest) SetMaterialIds(v string) *SubmitStoryboardMaterialGenerateRequest {
	s.MaterialIds = &v
	return s
}

func (s *SubmitStoryboardMaterialGenerateRequest) SetStoryboardId(v string) *SubmitStoryboardMaterialGenerateRequest {
	s.StoryboardId = &v
	return s
}

func (s *SubmitStoryboardMaterialGenerateRequest) Validate() error {
	return dara.Validate(s)
}

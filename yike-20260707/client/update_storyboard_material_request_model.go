// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateStoryboardMaterialRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaterials(v string) *UpdateStoryboardMaterialRequest
	GetMaterials() *string
	SetStoryboardId(v string) *UpdateStoryboardMaterialRequest
	GetStoryboardId() *string
}

type UpdateStoryboardMaterialRequest struct {
	// The material information.
	//
	// example:
	//
	// [{\"materialType\":\"image\",\"sourceType\":\"asset\",\"assetUrl\":\"http://aiacs.idlbv65r.prod.xaliyun.com/probe2.png\"}]
	Materials *string `json:"Materials,omitempty" xml:"Materials,omitempty"`
	// The storyboard ID.
	//
	// example:
	//
	// xxx134xxx
	StoryboardId *string `json:"StoryboardId,omitempty" xml:"StoryboardId,omitempty"`
}

func (s UpdateStoryboardMaterialRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateStoryboardMaterialRequest) GoString() string {
	return s.String()
}

func (s *UpdateStoryboardMaterialRequest) GetMaterials() *string {
	return s.Materials
}

func (s *UpdateStoryboardMaterialRequest) GetStoryboardId() *string {
	return s.StoryboardId
}

func (s *UpdateStoryboardMaterialRequest) SetMaterials(v string) *UpdateStoryboardMaterialRequest {
	s.Materials = &v
	return s
}

func (s *UpdateStoryboardMaterialRequest) SetStoryboardId(v string) *UpdateStoryboardMaterialRequest {
	s.StoryboardId = &v
	return s
}

func (s *UpdateStoryboardMaterialRequest) Validate() error {
	return dara.Validate(s)
}

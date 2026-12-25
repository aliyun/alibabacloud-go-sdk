// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMerchandisePlacementDetectionProRequest interface {
	dara.Model
	String() string
	GoString() string
	SetImageUrl(v string) *MerchandisePlacementDetectionProRequest
	GetImageUrl() *string
	SetRagId(v string) *MerchandisePlacementDetectionProRequest
	GetRagId() *string
	SetRule(v string) *MerchandisePlacementDetectionProRequest
	GetRule() *string
	SetTopK(v int32) *MerchandisePlacementDetectionProRequest
	GetTopK() *int32
	SetType(v string) *MerchandisePlacementDetectionProRequest
	GetType() *string
}

type MerchandisePlacementDetectionProRequest struct {
	// The HTTPS URL of the display image to be detected.
	//
	// This parameter is required.
	//
	// example:
	//
	// https://example.com/image.jpg
	ImageUrl *string `json:"ImageUrl,omitempty" xml:"ImageUrl,omitempty"`
	// example:
	//
	// kb-202609120001
	RagId *string `json:"RagId,omitempty" xml:"RagId,omitempty"`
	// The detection rule. If this parameter is not empty, it takes precedence as the model prompt.
	//
	// example:
	//
	// Recognize all Genki Forest beverages on the shelf and draw bounding boxes around their positions
	Rule *string `json:"Rule,omitempty" xml:"Rule,omitempty"`
	// example:
	//
	// 5
	TopK *int32 `json:"TopK,omitempty" xml:"TopK,omitempty"`
	// The product type. If the Rule parameter is empty, you must set this parameter to Genki Forest.
	//
	// example:
	//
	// Genki Forest
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s MerchandisePlacementDetectionProRequest) String() string {
	return dara.Prettify(s)
}

func (s MerchandisePlacementDetectionProRequest) GoString() string {
	return s.String()
}

func (s *MerchandisePlacementDetectionProRequest) GetImageUrl() *string {
	return s.ImageUrl
}

func (s *MerchandisePlacementDetectionProRequest) GetRagId() *string {
	return s.RagId
}

func (s *MerchandisePlacementDetectionProRequest) GetRule() *string {
	return s.Rule
}

func (s *MerchandisePlacementDetectionProRequest) GetTopK() *int32 {
	return s.TopK
}

func (s *MerchandisePlacementDetectionProRequest) GetType() *string {
	return s.Type
}

func (s *MerchandisePlacementDetectionProRequest) SetImageUrl(v string) *MerchandisePlacementDetectionProRequest {
	s.ImageUrl = &v
	return s
}

func (s *MerchandisePlacementDetectionProRequest) SetRagId(v string) *MerchandisePlacementDetectionProRequest {
	s.RagId = &v
	return s
}

func (s *MerchandisePlacementDetectionProRequest) SetRule(v string) *MerchandisePlacementDetectionProRequest {
	s.Rule = &v
	return s
}

func (s *MerchandisePlacementDetectionProRequest) SetTopK(v int32) *MerchandisePlacementDetectionProRequest {
	s.TopK = &v
	return s
}

func (s *MerchandisePlacementDetectionProRequest) SetType(v string) *MerchandisePlacementDetectionProRequest {
	s.Type = &v
	return s
}

func (s *MerchandisePlacementDetectionProRequest) Validate() error {
	return dara.Validate(s)
}

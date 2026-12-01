// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCustomTemplatesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetName(v string) *ListCustomTemplatesRequest
	GetName() *string
	SetOrderBy(v string) *ListCustomTemplatesRequest
	GetOrderBy() *string
	SetPageNumber(v int32) *ListCustomTemplatesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListCustomTemplatesRequest
	GetPageSize() *int32
	SetSubtype(v string) *ListCustomTemplatesRequest
	GetSubtype() *string
	SetTemplateId(v string) *ListCustomTemplatesRequest
	GetTemplateId() *string
	SetType(v string) *ListCustomTemplatesRequest
	GetType() *string
}

type ListCustomTemplatesRequest struct {
	// The template name.
	//
	// example:
	//
	// test-template
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The sort order. Valid values:
	//
	// - CreateTimeDesc: Sorts by creation time in descending order.
	//
	// - CreateTimeAsc: Sorts by creation time in ascending order.
	//
	// example:
	//
	// CreateTimeDesc
	OrderBy *string `json:"OrderBy,omitempty" xml:"OrderBy,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The template subtype ID. Valid values:
	//
	// - Subtypes for transcode templates:
	//
	//     - 1: Normal transcode template (Normal).
	//
	//     - 2: Audio transcode template (AudioTranscode).
	//
	//     - 3: Remux (Remux).
	//
	//     - 4: Narrowband HD 1.0 (NarrowBandV1).
	//
	//     - 5: Narrowband HD 2.0 (NarrowBandV2).
	//
	// - Subtypes for snapshot templates:
	//
	//     - 1: Normal snapshot or static snapshot (Normal).
	//
	//     - 2: Sprite snapshot (Sprite).
	//
	//     - 3: WebVTT snapshot (WebVtt).
	//
	// - Subtypes for AI content moderation templates:
	//
	//     - 1: Video moderation (Video).
	//
	//     - 2: Audio moderation (Audio).
	//
	//     - 3: Image moderation (Image).
	//
	// - Subtypes for AI intelligent erasure templates:
	//
	//     - 1: Logo erasure (VideoDelogo).
	//
	//     - 2: Subtitle erasure (VideoDetext).
	//
	// example:
	//
	// 2
	Subtype *string `json:"Subtype,omitempty" xml:"Subtype,omitempty"`
	// The template ID.
	//
	// example:
	//
	// ****96e8864746a0b6f3****
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The templatetype. Separate multiple values with commas. Valid values:
	//
	// - 1: Transcode template.
	//
	// - 2: Snapshot template.
	//
	// - 3: Animated image template.
	//
	// - 4: Image watermark template.
	//
	// - 5: Text watermark template.
	//
	// - 6: Subtitle template.
	//
	// - 7: AI content moderation.
	//
	// - 8: AI intelligent cover.
	//
	// - 9: AI intelligent erasure.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s ListCustomTemplatesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCustomTemplatesRequest) GoString() string {
	return s.String()
}

func (s *ListCustomTemplatesRequest) GetName() *string {
	return s.Name
}

func (s *ListCustomTemplatesRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *ListCustomTemplatesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListCustomTemplatesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListCustomTemplatesRequest) GetSubtype() *string {
	return s.Subtype
}

func (s *ListCustomTemplatesRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *ListCustomTemplatesRequest) GetType() *string {
	return s.Type
}

func (s *ListCustomTemplatesRequest) SetName(v string) *ListCustomTemplatesRequest {
	s.Name = &v
	return s
}

func (s *ListCustomTemplatesRequest) SetOrderBy(v string) *ListCustomTemplatesRequest {
	s.OrderBy = &v
	return s
}

func (s *ListCustomTemplatesRequest) SetPageNumber(v int32) *ListCustomTemplatesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListCustomTemplatesRequest) SetPageSize(v int32) *ListCustomTemplatesRequest {
	s.PageSize = &v
	return s
}

func (s *ListCustomTemplatesRequest) SetSubtype(v string) *ListCustomTemplatesRequest {
	s.Subtype = &v
	return s
}

func (s *ListCustomTemplatesRequest) SetTemplateId(v string) *ListCustomTemplatesRequest {
	s.TemplateId = &v
	return s
}

func (s *ListCustomTemplatesRequest) SetType(v string) *ListCustomTemplatesRequest {
	s.Type = &v
	return s
}

func (s *ListCustomTemplatesRequest) Validate() error {
	return dara.Validate(s)
}

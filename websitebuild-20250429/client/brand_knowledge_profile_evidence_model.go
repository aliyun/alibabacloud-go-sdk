// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeProfileEvidence interface {
	dara.Model
	String() string
	GoString() string
	SetExcerpt(v string) *BrandKnowledgeProfileEvidence
	GetExcerpt() *string
	SetField(v string) *BrandKnowledgeProfileEvidence
	GetField() *string
	SetPageId(v string) *BrandKnowledgeProfileEvidence
	GetPageId() *string
	SetUrl(v string) *BrandKnowledgeProfileEvidence
	GetUrl() *string
}

type BrandKnowledgeProfileEvidence struct {
	// example:
	//
	// 提供企业协同软件与实施服务。
	Excerpt *string `json:"Excerpt,omitempty" xml:"Excerpt,omitempty"`
	// example:
	//
	// positioning
	Field *string `json:"Field,omitempty" xml:"Field,omitempty"`
	// example:
	//
	// bwp_example001
	PageId *string `json:"PageId,omitempty" xml:"PageId,omitempty"`
	// example:
	//
	// https://example.com/about
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
}

func (s BrandKnowledgeProfileEvidence) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeProfileEvidence) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeProfileEvidence) GetExcerpt() *string {
	return s.Excerpt
}

func (s *BrandKnowledgeProfileEvidence) GetField() *string {
	return s.Field
}

func (s *BrandKnowledgeProfileEvidence) GetPageId() *string {
	return s.PageId
}

func (s *BrandKnowledgeProfileEvidence) GetUrl() *string {
	return s.Url
}

func (s *BrandKnowledgeProfileEvidence) SetExcerpt(v string) *BrandKnowledgeProfileEvidence {
	s.Excerpt = &v
	return s
}

func (s *BrandKnowledgeProfileEvidence) SetField(v string) *BrandKnowledgeProfileEvidence {
	s.Field = &v
	return s
}

func (s *BrandKnowledgeProfileEvidence) SetPageId(v string) *BrandKnowledgeProfileEvidence {
	s.PageId = &v
	return s
}

func (s *BrandKnowledgeProfileEvidence) SetUrl(v string) *BrandKnowledgeProfileEvidence {
	s.Url = &v
	return s
}

func (s *BrandKnowledgeProfileEvidence) Validate() error {
	return dara.Validate(s)
}

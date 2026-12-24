// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeIntakePreview interface {
	dara.Model
	String() string
	GoString() string
	SetContent(v string) *BrandKnowledgeIntakePreview
	GetContent() *string
	SetDescription(v string) *BrandKnowledgeIntakePreview
	GetDescription() *string
	SetPages(v []*BrandKnowledgePageLink) *BrandKnowledgeIntakePreview
	GetPages() []*BrandKnowledgePageLink
	SetSourceUrl(v string) *BrandKnowledgeIntakePreview
	GetSourceUrl() *string
	SetTitle(v string) *BrandKnowledgeIntakePreview
	GetTitle() *string
}

type BrandKnowledgeIntakePreview struct {
	// example:
	//
	// 示例科技提供企业软件服务。
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	// example:
	//
	// 面向企业提供软件服务
	Description *string                   `json:"Description,omitempty" xml:"Description,omitempty"`
	Pages       []*BrandKnowledgePageLink `json:"Pages,omitempty" xml:"Pages,omitempty" type:"Repeated"`
	// example:
	//
	// https://example.com/about
	SourceUrl *string `json:"SourceUrl,omitempty" xml:"SourceUrl,omitempty"`
	// example:
	//
	// 关于示例科技
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s BrandKnowledgeIntakePreview) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeIntakePreview) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeIntakePreview) GetContent() *string {
	return s.Content
}

func (s *BrandKnowledgeIntakePreview) GetDescription() *string {
	return s.Description
}

func (s *BrandKnowledgeIntakePreview) GetPages() []*BrandKnowledgePageLink {
	return s.Pages
}

func (s *BrandKnowledgeIntakePreview) GetSourceUrl() *string {
	return s.SourceUrl
}

func (s *BrandKnowledgeIntakePreview) GetTitle() *string {
	return s.Title
}

func (s *BrandKnowledgeIntakePreview) SetContent(v string) *BrandKnowledgeIntakePreview {
	s.Content = &v
	return s
}

func (s *BrandKnowledgeIntakePreview) SetDescription(v string) *BrandKnowledgeIntakePreview {
	s.Description = &v
	return s
}

func (s *BrandKnowledgeIntakePreview) SetPages(v []*BrandKnowledgePageLink) *BrandKnowledgeIntakePreview {
	s.Pages = v
	return s
}

func (s *BrandKnowledgeIntakePreview) SetSourceUrl(v string) *BrandKnowledgeIntakePreview {
	s.SourceUrl = &v
	return s
}

func (s *BrandKnowledgeIntakePreview) SetTitle(v string) *BrandKnowledgeIntakePreview {
	s.Title = &v
	return s
}

func (s *BrandKnowledgeIntakePreview) Validate() error {
	if s.Pages != nil {
		for _, item := range s.Pages {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

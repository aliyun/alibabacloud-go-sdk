// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgePageLink interface {
	dara.Model
	String() string
	GoString() string
	SetTitle(v string) *BrandKnowledgePageLink
	GetTitle() *string
	SetUrl(v string) *BrandKnowledgePageLink
	GetUrl() *string
}

type BrandKnowledgePageLink struct {
	// The web page or content title.
	//
	// example:
	//
	// About Sample Technology
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// The original web address.
	//
	// example:
	//
	// https://example.com/about
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
}

func (s BrandKnowledgePageLink) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgePageLink) GoString() string {
	return s.String()
}

func (s *BrandKnowledgePageLink) GetTitle() *string {
	return s.Title
}

func (s *BrandKnowledgePageLink) GetUrl() *string {
	return s.Url
}

func (s *BrandKnowledgePageLink) SetTitle(v string) *BrandKnowledgePageLink {
	s.Title = &v
	return s
}

func (s *BrandKnowledgePageLink) SetUrl(v string) *BrandKnowledgePageLink {
	s.Url = &v
	return s
}

func (s *BrandKnowledgePageLink) Validate() error {
	return dara.Validate(s)
}

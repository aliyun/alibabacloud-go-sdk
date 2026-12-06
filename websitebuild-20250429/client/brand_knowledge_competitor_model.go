// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeCompetitor interface {
	dara.Model
	String() string
	GoString() string
	SetIdentifierList(v []*string) *BrandKnowledgeCompetitor
	GetIdentifierList() []*string
	SetName(v string) *BrandKnowledgeCompetitor
	GetName() *string
	SetUrl(v string) *BrandKnowledgeCompetitor
	GetUrl() *string
}

type BrandKnowledgeCompetitor struct {
	// The competitor aliases.
	IdentifierList []*string `json:"IdentifierList,omitempty" xml:"IdentifierList,omitempty" type:"Repeated"`
	// The competitor name.
	//
	// example:
	//
	// Sample collaboration
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The competitor official website.
	//
	// example:
	//
	// https://example.com
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
}

func (s BrandKnowledgeCompetitor) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeCompetitor) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeCompetitor) GetIdentifierList() []*string {
	return s.IdentifierList
}

func (s *BrandKnowledgeCompetitor) GetName() *string {
	return s.Name
}

func (s *BrandKnowledgeCompetitor) GetUrl() *string {
	return s.Url
}

func (s *BrandKnowledgeCompetitor) SetIdentifierList(v []*string) *BrandKnowledgeCompetitor {
	s.IdentifierList = v
	return s
}

func (s *BrandKnowledgeCompetitor) SetName(v string) *BrandKnowledgeCompetitor {
	s.Name = &v
	return s
}

func (s *BrandKnowledgeCompetitor) SetUrl(v string) *BrandKnowledgeCompetitor {
	s.Url = &v
	return s
}

func (s *BrandKnowledgeCompetitor) Validate() error {
	return dara.Validate(s)
}

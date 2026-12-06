// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeProfile interface {
	dara.Model
	String() string
	GoString() string
	SetAdvantages(v string) *BrandKnowledgeProfile
	GetAdvantages() *string
	SetCompetitors(v []*BrandKnowledgeCompetitor) *BrandKnowledgeProfile
	GetCompetitors() []*BrandKnowledgeCompetitor
	SetFaqs(v []*BrandKnowledgeFaq) *BrandKnowledgeProfile
	GetFaqs() []*BrandKnowledgeFaq
	SetIdentifierList(v []*string) *BrandKnowledgeProfile
	GetIdentifierList() []*string
	SetKeywords(v []*string) *BrandKnowledgeProfile
	GetKeywords() []*string
	SetPositioning(v string) *BrandKnowledgeProfile
	GetPositioning() *string
	SetProducts(v string) *BrandKnowledgeProfile
	GetProducts() *string
	SetTargetAudience(v string) *BrandKnowledgeProfile
	GetTargetAudience() *string
	SetWritingTone(v string) *BrandKnowledgeProfile
	GetWritingTone() *string
}

type BrandKnowledgeProfile struct {
	// The differentiating advantages of the brand.
	//
	// example:
	//
	// Implementation support based on business processes
	Advantages *string `json:"Advantages,omitempty" xml:"Advantages,omitempty"`
	// The confirmed competitors.
	Competitors []*BrandKnowledgeCompetitor `json:"Competitors,omitempty" xml:"Competitors,omitempty" type:"Repeated"`
	// The list of brand FAQs with answers.
	Faqs []*BrandKnowledgeFaq `json:"Faqs,omitempty" xml:"Faqs,omitempty" type:"Repeated"`
	// The confirmed brand aliases.
	IdentifierList []*string `json:"IdentifierList,omitempty" xml:"IdentifierList,omitempty" type:"Repeated"`
	// The list of core brand keywords.
	Keywords []*string `json:"Keywords,omitempty" xml:"Keywords,omitempty" type:"Repeated"`
	// The one-sentence brand positioning statement.
	//
	// example:
	//
	// Software service provider for small and medium-sized enterprises
	Positioning *string `json:"Positioning,omitempty" xml:"Positioning,omitempty"`
	// The core products and services of the brand.
	//
	// example:
	//
	// Enterprise collaboration software and implementation services
	Products *string `json:"Products,omitempty" xml:"Products,omitempty"`
	// The target audience of the brand.
	//
	// example:
	//
	// Operations teams of small and medium-sized enterprises
	TargetAudience *string `json:"TargetAudience,omitempty" xml:"TargetAudience,omitempty"`
	// The writing tone used for content creation.
	//
	// example:
	//
	// Pragmatic and clear
	WritingTone *string `json:"WritingTone,omitempty" xml:"WritingTone,omitempty"`
}

func (s BrandKnowledgeProfile) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeProfile) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeProfile) GetAdvantages() *string {
	return s.Advantages
}

func (s *BrandKnowledgeProfile) GetCompetitors() []*BrandKnowledgeCompetitor {
	return s.Competitors
}

func (s *BrandKnowledgeProfile) GetFaqs() []*BrandKnowledgeFaq {
	return s.Faqs
}

func (s *BrandKnowledgeProfile) GetIdentifierList() []*string {
	return s.IdentifierList
}

func (s *BrandKnowledgeProfile) GetKeywords() []*string {
	return s.Keywords
}

func (s *BrandKnowledgeProfile) GetPositioning() *string {
	return s.Positioning
}

func (s *BrandKnowledgeProfile) GetProducts() *string {
	return s.Products
}

func (s *BrandKnowledgeProfile) GetTargetAudience() *string {
	return s.TargetAudience
}

func (s *BrandKnowledgeProfile) GetWritingTone() *string {
	return s.WritingTone
}

func (s *BrandKnowledgeProfile) SetAdvantages(v string) *BrandKnowledgeProfile {
	s.Advantages = &v
	return s
}

func (s *BrandKnowledgeProfile) SetCompetitors(v []*BrandKnowledgeCompetitor) *BrandKnowledgeProfile {
	s.Competitors = v
	return s
}

func (s *BrandKnowledgeProfile) SetFaqs(v []*BrandKnowledgeFaq) *BrandKnowledgeProfile {
	s.Faqs = v
	return s
}

func (s *BrandKnowledgeProfile) SetIdentifierList(v []*string) *BrandKnowledgeProfile {
	s.IdentifierList = v
	return s
}

func (s *BrandKnowledgeProfile) SetKeywords(v []*string) *BrandKnowledgeProfile {
	s.Keywords = v
	return s
}

func (s *BrandKnowledgeProfile) SetPositioning(v string) *BrandKnowledgeProfile {
	s.Positioning = &v
	return s
}

func (s *BrandKnowledgeProfile) SetProducts(v string) *BrandKnowledgeProfile {
	s.Products = &v
	return s
}

func (s *BrandKnowledgeProfile) SetTargetAudience(v string) *BrandKnowledgeProfile {
	s.TargetAudience = &v
	return s
}

func (s *BrandKnowledgeProfile) SetWritingTone(v string) *BrandKnowledgeProfile {
	s.WritingTone = &v
	return s
}

func (s *BrandKnowledgeProfile) Validate() error {
	if s.Competitors != nil {
		for _, item := range s.Competitors {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Faqs != nil {
		for _, item := range s.Faqs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

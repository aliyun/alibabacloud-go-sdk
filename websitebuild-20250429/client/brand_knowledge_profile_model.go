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
	SetCustomers(v string) *BrandKnowledgeProfile
	GetCustomers() *string
	SetFaqs(v []*BrandKnowledgeFaq) *BrandKnowledgeProfile
	GetFaqs() []*BrandKnowledgeFaq
	SetGaps(v *BrandKnowledgeGaps) *BrandKnowledgeProfile
	GetGaps() *BrandKnowledgeGaps
	SetIdentifierList(v []*string) *BrandKnowledgeProfile
	GetIdentifierList() []*string
	SetIdentity(v string) *BrandKnowledgeProfile
	GetIdentity() *string
	SetKeywords(v []*string) *BrandKnowledgeProfile
	GetKeywords() []*string
	SetOfferings(v string) *BrandKnowledgeProfile
	GetOfferings() *string
	SetPerception(v string) *BrandKnowledgeProfile
	GetPerception() *string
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
	// The differentiated advantages of the brand.
	//
	// example:
	//
	// Provides implementation support based on business processes
	Advantages *string `json:"Advantages,omitempty" xml:"Advantages,omitempty"`
	// The confirmed competitors.
	Competitors []*BrandKnowledgeCompetitor `json:"Competitors,omitempty" xml:"Competitors,omitempty" type:"Repeated"`
	// The target customer description.
	//
	// example:
	//
	// Primarily serves operations teams of small and medium-sized enterprises that require cross-departmental collaboration
	Customers *string `json:"Customers,omitempty" xml:"Customers,omitempty"`
	// The list of brand FAQs with answers.
	Faqs []*BrandKnowledgeFaq `json:"Faqs,omitempty" xml:"Faqs,omitempty" type:"Repeated"`
	// The profile gaps and obvious conflicts.
	Gaps *BrandKnowledgeGaps `json:"Gaps,omitempty" xml:"Gaps,omitempty"`
	// The confirmed brand aliases.
	IdentifierList []*string `json:"IdentifierList,omitempty" xml:"IdentifierList,omitempty" type:"Repeated"`
	// The brand identity description.
	//
	// example:
	//
	// Example Technology is a collaborative software service provider for small and medium-sized enterprises
	Identity *string `json:"Identity,omitempty" xml:"Identity,omitempty"`
	// The list of core brand keywords.
	Keywords []*string `json:"Keywords,omitempty" xml:"Keywords,omitempty" type:"Repeated"`
	// The products and services description.
	//
	// example:
	//
	// Provides task collaboration, project progress tracking, and online approval features
	Offerings *string `json:"Offerings,omitempty" xml:"Offerings,omitempty"`
	// The brand perception based on the profile.
	//
	// example:
	//
	// Values ease of use and emphasizes team collaboration and operational efficiency
	Perception *string `json:"Perception,omitempty" xml:"Perception,omitempty"`
	// The one-sentence brand positioning.
	//
	// example:
	//
	// Software service provider for small and medium-sized enterprises
	Positioning *string `json:"Positioning,omitempty" xml:"Positioning,omitempty"`
	// The main brand products and services.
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
	// The writing tone for content creation.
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

func (s *BrandKnowledgeProfile) GetCustomers() *string {
	return s.Customers
}

func (s *BrandKnowledgeProfile) GetFaqs() []*BrandKnowledgeFaq {
	return s.Faqs
}

func (s *BrandKnowledgeProfile) GetGaps() *BrandKnowledgeGaps {
	return s.Gaps
}

func (s *BrandKnowledgeProfile) GetIdentifierList() []*string {
	return s.IdentifierList
}

func (s *BrandKnowledgeProfile) GetIdentity() *string {
	return s.Identity
}

func (s *BrandKnowledgeProfile) GetKeywords() []*string {
	return s.Keywords
}

func (s *BrandKnowledgeProfile) GetOfferings() *string {
	return s.Offerings
}

func (s *BrandKnowledgeProfile) GetPerception() *string {
	return s.Perception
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

func (s *BrandKnowledgeProfile) SetCustomers(v string) *BrandKnowledgeProfile {
	s.Customers = &v
	return s
}

func (s *BrandKnowledgeProfile) SetFaqs(v []*BrandKnowledgeFaq) *BrandKnowledgeProfile {
	s.Faqs = v
	return s
}

func (s *BrandKnowledgeProfile) SetGaps(v *BrandKnowledgeGaps) *BrandKnowledgeProfile {
	s.Gaps = v
	return s
}

func (s *BrandKnowledgeProfile) SetIdentifierList(v []*string) *BrandKnowledgeProfile {
	s.IdentifierList = v
	return s
}

func (s *BrandKnowledgeProfile) SetIdentity(v string) *BrandKnowledgeProfile {
	s.Identity = &v
	return s
}

func (s *BrandKnowledgeProfile) SetKeywords(v []*string) *BrandKnowledgeProfile {
	s.Keywords = v
	return s
}

func (s *BrandKnowledgeProfile) SetOfferings(v string) *BrandKnowledgeProfile {
	s.Offerings = &v
	return s
}

func (s *BrandKnowledgeProfile) SetPerception(v string) *BrandKnowledgeProfile {
	s.Perception = &v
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
	if s.Gaps != nil {
		if err := s.Gaps.Validate(); err != nil {
			return err
		}
	}
	return nil
}

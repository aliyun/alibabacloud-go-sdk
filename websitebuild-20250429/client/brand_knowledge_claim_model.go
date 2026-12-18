// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeClaim interface {
	dara.Model
	String() string
	GoString() string
	SetClaim(v string) *BrandKnowledgeClaim
	GetClaim() *string
	SetExcerpt(v string) *BrandKnowledgeClaim
	GetExcerpt() *string
	SetSourceId(v string) *BrandKnowledgeClaim
	GetSourceId() *string
	SetSourceTitle(v string) *BrandKnowledgeClaim
	GetSourceTitle() *string
}

type BrandKnowledgeClaim struct {
	// The claim in the material.
	//
	// example:
	//
	// Standard Edition service starts at 2,000 CNY per month
	Claim *string `json:"Claim,omitempty" xml:"Claim,omitempty"`
	// The source text excerpt.
	//
	// example:
	//
	// Standard Edition service starts at 2,000 CNY per month, including basic implementation support
	Excerpt *string `json:"Excerpt,omitempty" xml:"Excerpt,omitempty"`
	// The source material ID.
	//
	// example:
	//
	// bkd_example001
	SourceId *string `json:"SourceId,omitempty" xml:"SourceId,omitempty"`
	// The source material name.
	//
	// example:
	//
	// Standard Edition service manual
	SourceTitle *string `json:"SourceTitle,omitempty" xml:"SourceTitle,omitempty"`
}

func (s BrandKnowledgeClaim) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeClaim) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeClaim) GetClaim() *string {
	return s.Claim
}

func (s *BrandKnowledgeClaim) GetExcerpt() *string {
	return s.Excerpt
}

func (s *BrandKnowledgeClaim) GetSourceId() *string {
	return s.SourceId
}

func (s *BrandKnowledgeClaim) GetSourceTitle() *string {
	return s.SourceTitle
}

func (s *BrandKnowledgeClaim) SetClaim(v string) *BrandKnowledgeClaim {
	s.Claim = &v
	return s
}

func (s *BrandKnowledgeClaim) SetExcerpt(v string) *BrandKnowledgeClaim {
	s.Excerpt = &v
	return s
}

func (s *BrandKnowledgeClaim) SetSourceId(v string) *BrandKnowledgeClaim {
	s.SourceId = &v
	return s
}

func (s *BrandKnowledgeClaim) SetSourceTitle(v string) *BrandKnowledgeClaim {
	s.SourceTitle = &v
	return s
}

func (s *BrandKnowledgeClaim) Validate() error {
	return dara.Validate(s)
}

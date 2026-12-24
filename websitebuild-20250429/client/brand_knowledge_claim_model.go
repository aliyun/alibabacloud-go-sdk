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
	// example:
	//
	// 标准版服务每月 2,000 元起。
	Claim *string `json:"Claim,omitempty" xml:"Claim,omitempty"`
	// example:
	//
	// 标准版服务每月 2,000 元起，含基础实施支持。
	Excerpt *string `json:"Excerpt,omitempty" xml:"Excerpt,omitempty"`
	// example:
	//
	// bkd_example001
	SourceId *string `json:"SourceId,omitempty" xml:"SourceId,omitempty"`
	// example:
	//
	// 标准版服务手册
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

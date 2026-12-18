// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeMissing interface {
	dara.Model
	String() string
	GoString() string
	SetMissing(v string) *BrandKnowledgeMissing
	GetMissing() *string
	SetSuggestMaterial(v string) *BrandKnowledgeMissing
	GetSuggestMaterial() *string
}

type BrandKnowledgeMissing struct {
	// The content not covered in the materials.
	//
	// example:
	//
	// Missing the main feature differences between the Standard Edition and the Professional Edition
	Missing *string `json:"Missing,omitempty" xml:"Missing,omitempty"`
	// The suggested supplementary materials.
	//
	// example:
	//
	// Supplement the existing service version comparison table
	SuggestMaterial *string `json:"SuggestMaterial,omitempty" xml:"SuggestMaterial,omitempty"`
}

func (s BrandKnowledgeMissing) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeMissing) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeMissing) GetMissing() *string {
	return s.Missing
}

func (s *BrandKnowledgeMissing) GetSuggestMaterial() *string {
	return s.SuggestMaterial
}

func (s *BrandKnowledgeMissing) SetMissing(v string) *BrandKnowledgeMissing {
	s.Missing = &v
	return s
}

func (s *BrandKnowledgeMissing) SetSuggestMaterial(v string) *BrandKnowledgeMissing {
	s.SuggestMaterial = &v
	return s
}

func (s *BrandKnowledgeMissing) Validate() error {
	return dara.Validate(s)
}

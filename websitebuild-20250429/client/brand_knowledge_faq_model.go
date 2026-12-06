// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeFaq interface {
	dara.Model
	String() string
	GoString() string
	SetAnswer(v string) *BrandKnowledgeFaq
	GetAnswer() *string
	SetQuestion(v string) *BrandKnowledgeFaq
	GetQuestion() *string
}

type BrandKnowledgeFaq struct {
	// The answer to the FAQ.
	//
	// example:
	//
	// Implementation services can be provided within the agreed scope
	Answer *string `json:"Answer,omitempty" xml:"Answer,omitempty"`
	// The FAQ text.
	//
	// example:
	//
	// Are implementation services provided?
	Question *string `json:"Question,omitempty" xml:"Question,omitempty"`
}

func (s BrandKnowledgeFaq) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeFaq) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeFaq) GetAnswer() *string {
	return s.Answer
}

func (s *BrandKnowledgeFaq) GetQuestion() *string {
	return s.Question
}

func (s *BrandKnowledgeFaq) SetAnswer(v string) *BrandKnowledgeFaq {
	s.Answer = &v
	return s
}

func (s *BrandKnowledgeFaq) SetQuestion(v string) *BrandKnowledgeFaq {
	s.Question = &v
	return s
}

func (s *BrandKnowledgeFaq) Validate() error {
	return dara.Validate(s)
}

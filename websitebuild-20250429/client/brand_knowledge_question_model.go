// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeQuestion interface {
	dara.Model
	String() string
	GoString() string
	SetPrompt(v string) *BrandKnowledgeQuestion
	GetPrompt() *string
	SetPurpose(v string) *BrandKnowledgeQuestion
	GetPurpose() *string
	SetQuestionType(v string) *BrandKnowledgeQuestion
	GetQuestionType() *string
	SetTopic(v string) *BrandKnowledgeQuestion
	GetTopic() *string
}

type BrandKnowledgeQuestion struct {
	// The full question used for monitoring.
	//
	// example:
	//
	// How to select enterprise software?
	Prompt *string `json:"Prompt,omitempty" xml:"Prompt,omitempty"`
	// The purpose of the monitoring issue.
	//
	// example:
	//
	// NORMAL
	Purpose *string `json:"Purpose,omitempty" xml:"Purpose,omitempty"`
	// The optional GEO question type. This field is empty if it is not recorded in history.
	//
	// example:
	//
	// product_comparison
	QuestionType *string `json:"QuestionType,omitempty" xml:"QuestionType,omitempty"`
	// The topic of the monitoring issue.
	//
	// example:
	//
	// Product selection
	Topic *string `json:"Topic,omitempty" xml:"Topic,omitempty"`
}

func (s BrandKnowledgeQuestion) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeQuestion) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeQuestion) GetPrompt() *string {
	return s.Prompt
}

func (s *BrandKnowledgeQuestion) GetPurpose() *string {
	return s.Purpose
}

func (s *BrandKnowledgeQuestion) GetQuestionType() *string {
	return s.QuestionType
}

func (s *BrandKnowledgeQuestion) GetTopic() *string {
	return s.Topic
}

func (s *BrandKnowledgeQuestion) SetPrompt(v string) *BrandKnowledgeQuestion {
	s.Prompt = &v
	return s
}

func (s *BrandKnowledgeQuestion) SetPurpose(v string) *BrandKnowledgeQuestion {
	s.Purpose = &v
	return s
}

func (s *BrandKnowledgeQuestion) SetQuestionType(v string) *BrandKnowledgeQuestion {
	s.QuestionType = &v
	return s
}

func (s *BrandKnowledgeQuestion) SetTopic(v string) *BrandKnowledgeQuestion {
	s.Topic = &v
	return s
}

func (s *BrandKnowledgeQuestion) Validate() error {
	return dara.Validate(s)
}

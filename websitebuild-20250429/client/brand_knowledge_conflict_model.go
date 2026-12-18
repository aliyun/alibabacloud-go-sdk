// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeConflict interface {
	dara.Model
	String() string
	GoString() string
	SetA(v *BrandKnowledgeClaim) *BrandKnowledgeConflict
	GetA() *BrandKnowledgeClaim
	SetB(v *BrandKnowledgeClaim) *BrandKnowledgeConflict
	GetB() *BrandKnowledgeClaim
	SetTopic(v string) *BrandKnowledgeConflict
	GetTopic() *string
}

type BrandKnowledgeConflict struct {
	// The statement in the first material.
	A *BrandKnowledgeClaim `json:"A,omitempty" xml:"A,omitempty"`
	// The statement in the second material.
	B *BrandKnowledgeClaim `json:"B,omitempty" xml:"B,omitempty"`
	// The conflicting item.
	//
	// example:
	//
	// Starting monthly price for the Standard Edition service
	Topic *string `json:"Topic,omitempty" xml:"Topic,omitempty"`
}

func (s BrandKnowledgeConflict) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeConflict) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeConflict) GetA() *BrandKnowledgeClaim {
	return s.A
}

func (s *BrandKnowledgeConflict) GetB() *BrandKnowledgeClaim {
	return s.B
}

func (s *BrandKnowledgeConflict) GetTopic() *string {
	return s.Topic
}

func (s *BrandKnowledgeConflict) SetA(v *BrandKnowledgeClaim) *BrandKnowledgeConflict {
	s.A = v
	return s
}

func (s *BrandKnowledgeConflict) SetB(v *BrandKnowledgeClaim) *BrandKnowledgeConflict {
	s.B = v
	return s
}

func (s *BrandKnowledgeConflict) SetTopic(v string) *BrandKnowledgeConflict {
	s.Topic = &v
	return s
}

func (s *BrandKnowledgeConflict) Validate() error {
	if s.A != nil {
		if err := s.A.Validate(); err != nil {
			return err
		}
	}
	if s.B != nil {
		if err := s.B.Validate(); err != nil {
			return err
		}
	}
	return nil
}

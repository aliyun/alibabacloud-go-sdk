// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeGaps interface {
	dara.Model
	String() string
	GoString() string
	SetConflicts(v []*BrandKnowledgeConflict) *BrandKnowledgeGaps
	GetConflicts() []*BrandKnowledgeConflict
	SetMissing(v []*BrandKnowledgeMissing) *BrandKnowledgeGaps
	GetMissing() []*BrandKnowledgeMissing
}

type BrandKnowledgeGaps struct {
	// The material conflicts.
	Conflicts []*BrandKnowledgeConflict `json:"Conflicts,omitempty" xml:"Conflicts,omitempty" type:"Repeated"`
	// The missing materials.
	Missing []*BrandKnowledgeMissing `json:"Missing,omitempty" xml:"Missing,omitempty" type:"Repeated"`
}

func (s BrandKnowledgeGaps) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeGaps) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeGaps) GetConflicts() []*BrandKnowledgeConflict {
	return s.Conflicts
}

func (s *BrandKnowledgeGaps) GetMissing() []*BrandKnowledgeMissing {
	return s.Missing
}

func (s *BrandKnowledgeGaps) SetConflicts(v []*BrandKnowledgeConflict) *BrandKnowledgeGaps {
	s.Conflicts = v
	return s
}

func (s *BrandKnowledgeGaps) SetMissing(v []*BrandKnowledgeMissing) *BrandKnowledgeGaps {
	s.Missing = v
	return s
}

func (s *BrandKnowledgeGaps) Validate() error {
	if s.Conflicts != nil {
		for _, item := range s.Conflicts {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Missing != nil {
		for _, item := range s.Missing {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

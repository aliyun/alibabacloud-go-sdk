// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeOperation interface {
	dara.Model
	String() string
	GoString() string
	SetDocumentId(v string) *BrandKnowledgeOperation
	GetDocumentId() *string
	SetStatus(v string) *BrandKnowledgeOperation
	GetStatus() *string
	SetTaskId(v string) *BrandKnowledgeOperation
	GetTaskId() *string
}

type BrandKnowledgeOperation struct {
	// The knowledge base document ID.
	//
	// example:
	//
	// bkd_example001
	DocumentId *string `json:"DocumentId,omitempty" xml:"DocumentId,omitempty"`
	// The processing status after the material operation.
	//
	// example:
	//
	// PARSING
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The task ID used to query the processing progress.
	//
	// example:
	//
	// bwb_example001
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s BrandKnowledgeOperation) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeOperation) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeOperation) GetDocumentId() *string {
	return s.DocumentId
}

func (s *BrandKnowledgeOperation) GetStatus() *string {
	return s.Status
}

func (s *BrandKnowledgeOperation) GetTaskId() *string {
	return s.TaskId
}

func (s *BrandKnowledgeOperation) SetDocumentId(v string) *BrandKnowledgeOperation {
	s.DocumentId = &v
	return s
}

func (s *BrandKnowledgeOperation) SetStatus(v string) *BrandKnowledgeOperation {
	s.Status = &v
	return s
}

func (s *BrandKnowledgeOperation) SetTaskId(v string) *BrandKnowledgeOperation {
	s.TaskId = &v
	return s
}

func (s *BrandKnowledgeOperation) Validate() error {
	return dara.Validate(s)
}

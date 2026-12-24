// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeInitialImport interface {
	dara.Model
	String() string
	GoString() string
	SetAnalysis(v *BrandKnowledgeProfileAnalysis) *BrandKnowledgeInitialImport
	GetAnalysis() *BrandKnowledgeProfileAnalysis
	SetCompletedCount(v int32) *BrandKnowledgeInitialImport
	GetCompletedCount() *int32
	SetDocumentIds(v []*string) *BrandKnowledgeInitialImport
	GetDocumentIds() []*string
	SetErrorCode(v string) *BrandKnowledgeInitialImport
	GetErrorCode() *string
	SetErrorMessage(v string) *BrandKnowledgeInitialImport
	GetErrorMessage() *string
	SetExpectedVersion(v int64) *BrandKnowledgeInitialImport
	GetExpectedVersion() *int64
	SetKnowledgeBaseId(v string) *BrandKnowledgeInitialImport
	GetKnowledgeBaseId() *string
	SetPhase(v string) *BrandKnowledgeInitialImport
	GetPhase() *string
	SetStatus(v string) *BrandKnowledgeInitialImport
	GetStatus() *string
	SetTaskId(v string) *BrandKnowledgeInitialImport
	GetTaskId() *string
	SetTotalCount(v int32) *BrandKnowledgeInitialImport
	GetTotalCount() *int32
	SetUrls(v []*string) *BrandKnowledgeInitialImport
	GetUrls() []*string
	SetWebsiteId(v string) *BrandKnowledgeInitialImport
	GetWebsiteId() *string
}

type BrandKnowledgeInitialImport struct {
	Analysis *BrandKnowledgeProfileAnalysis `json:"Analysis,omitempty" xml:"Analysis,omitempty"`
	// example:
	//
	// 3
	CompletedCount *int32    `json:"CompletedCount,omitempty" xml:"CompletedCount,omitempty"`
	DocumentIds    []*string `json:"DocumentIds,omitempty" xml:"DocumentIds,omitempty" type:"Repeated"`
	// example:
	//
	// BrandKnowledge.ImportFailed
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// example:
	//
	// 网页读取失败
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// example:
	//
	// 1
	ExpectedVersion *int64 `json:"ExpectedVersion,omitempty" xml:"ExpectedVersion,omitempty"`
	// example:
	//
	// bkb_example001
	KnowledgeBaseId *string `json:"KnowledgeBaseId,omitempty" xml:"KnowledgeBaseId,omitempty"`
	// example:
	//
	// COMPLETE
	Phase *string `json:"Phase,omitempty" xml:"Phase,omitempty"`
	// example:
	//
	// SUCCEEDED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// example:
	//
	// bki_example001
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// example:
	//
	// 4
	TotalCount *int32    `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
	Urls       []*string `json:"Urls,omitempty" xml:"Urls,omitempty" type:"Repeated"`
	// example:
	//
	// WS20261126000000000001
	WebsiteId *string `json:"WebsiteId,omitempty" xml:"WebsiteId,omitempty"`
}

func (s BrandKnowledgeInitialImport) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeInitialImport) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeInitialImport) GetAnalysis() *BrandKnowledgeProfileAnalysis {
	return s.Analysis
}

func (s *BrandKnowledgeInitialImport) GetCompletedCount() *int32 {
	return s.CompletedCount
}

func (s *BrandKnowledgeInitialImport) GetDocumentIds() []*string {
	return s.DocumentIds
}

func (s *BrandKnowledgeInitialImport) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *BrandKnowledgeInitialImport) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *BrandKnowledgeInitialImport) GetExpectedVersion() *int64 {
	return s.ExpectedVersion
}

func (s *BrandKnowledgeInitialImport) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *BrandKnowledgeInitialImport) GetPhase() *string {
	return s.Phase
}

func (s *BrandKnowledgeInitialImport) GetStatus() *string {
	return s.Status
}

func (s *BrandKnowledgeInitialImport) GetTaskId() *string {
	return s.TaskId
}

func (s *BrandKnowledgeInitialImport) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *BrandKnowledgeInitialImport) GetUrls() []*string {
	return s.Urls
}

func (s *BrandKnowledgeInitialImport) GetWebsiteId() *string {
	return s.WebsiteId
}

func (s *BrandKnowledgeInitialImport) SetAnalysis(v *BrandKnowledgeProfileAnalysis) *BrandKnowledgeInitialImport {
	s.Analysis = v
	return s
}

func (s *BrandKnowledgeInitialImport) SetCompletedCount(v int32) *BrandKnowledgeInitialImport {
	s.CompletedCount = &v
	return s
}

func (s *BrandKnowledgeInitialImport) SetDocumentIds(v []*string) *BrandKnowledgeInitialImport {
	s.DocumentIds = v
	return s
}

func (s *BrandKnowledgeInitialImport) SetErrorCode(v string) *BrandKnowledgeInitialImport {
	s.ErrorCode = &v
	return s
}

func (s *BrandKnowledgeInitialImport) SetErrorMessage(v string) *BrandKnowledgeInitialImport {
	s.ErrorMessage = &v
	return s
}

func (s *BrandKnowledgeInitialImport) SetExpectedVersion(v int64) *BrandKnowledgeInitialImport {
	s.ExpectedVersion = &v
	return s
}

func (s *BrandKnowledgeInitialImport) SetKnowledgeBaseId(v string) *BrandKnowledgeInitialImport {
	s.KnowledgeBaseId = &v
	return s
}

func (s *BrandKnowledgeInitialImport) SetPhase(v string) *BrandKnowledgeInitialImport {
	s.Phase = &v
	return s
}

func (s *BrandKnowledgeInitialImport) SetStatus(v string) *BrandKnowledgeInitialImport {
	s.Status = &v
	return s
}

func (s *BrandKnowledgeInitialImport) SetTaskId(v string) *BrandKnowledgeInitialImport {
	s.TaskId = &v
	return s
}

func (s *BrandKnowledgeInitialImport) SetTotalCount(v int32) *BrandKnowledgeInitialImport {
	s.TotalCount = &v
	return s
}

func (s *BrandKnowledgeInitialImport) SetUrls(v []*string) *BrandKnowledgeInitialImport {
	s.Urls = v
	return s
}

func (s *BrandKnowledgeInitialImport) SetWebsiteId(v string) *BrandKnowledgeInitialImport {
	s.WebsiteId = &v
	return s
}

func (s *BrandKnowledgeInitialImport) Validate() error {
	if s.Analysis != nil {
		if err := s.Analysis.Validate(); err != nil {
			return err
		}
	}
	return nil
}

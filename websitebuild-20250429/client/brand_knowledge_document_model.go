// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeDocument interface {
	dara.Model
	String() string
	GoString() string
	SetContentSufficient(v bool) *BrandKnowledgeDocument
	GetContentSufficient() *bool
	SetContentType(v string) *BrandKnowledgeDocument
	GetContentType() *string
	SetCreatedAt(v int64) *BrandKnowledgeDocument
	GetCreatedAt() *int64
	SetDeletable(v bool) *BrandKnowledgeDocument
	GetDeletable() *bool
	SetDisplayTitle(v string) *BrandKnowledgeDocument
	GetDisplayTitle() *string
	SetDocCategory(v string) *BrandKnowledgeDocument
	GetDocCategory() *string
	SetDocumentId(v string) *BrandKnowledgeDocument
	GetDocumentId() *string
	SetEnabled(v bool) *BrandKnowledgeDocument
	GetEnabled() *bool
	SetErrorCode(v string) *BrandKnowledgeDocument
	GetErrorCode() *string
	SetErrorMessage(v string) *BrandKnowledgeDocument
	GetErrorMessage() *string
	SetFileSize(v int64) *BrandKnowledgeDocument
	GetFileSize() *int64
	SetKeyTopics(v []*string) *BrandKnowledgeDocument
	GetKeyTopics() []*string
	SetKnowledgeBaseId(v string) *BrandKnowledgeDocument
	GetKnowledgeBaseId() *string
	SetMaterialId(v string) *BrandKnowledgeDocument
	GetMaterialId() *string
	SetOneLineSummary(v string) *BrandKnowledgeDocument
	GetOneLineSummary() *string
	SetOriginalName(v string) *BrandKnowledgeDocument
	GetOriginalName() *string
	SetProjectId(v string) *BrandKnowledgeDocument
	GetProjectId() *string
	SetReadyAt(v int64) *BrandKnowledgeDocument
	GetReadyAt() *int64
	SetStatus(v string) *BrandKnowledgeDocument
	GetStatus() *string
	SetStatusMessage(v string) *BrandKnowledgeDocument
	GetStatusMessage() *string
	SetSummaryErrorCode(v string) *BrandKnowledgeDocument
	GetSummaryErrorCode() *string
	SetSummaryStatus(v string) *BrandKnowledgeDocument
	GetSummaryStatus() *string
	SetUpdatedAt(v int64) *BrandKnowledgeDocument
	GetUpdatedAt() *int64
}

type BrandKnowledgeDocument struct {
	ContentSufficient *bool     `json:"ContentSufficient,omitempty" xml:"ContentSufficient,omitempty"`
	ContentType       *string   `json:"ContentType,omitempty" xml:"ContentType,omitempty"`
	CreatedAt         *int64    `json:"CreatedAt,omitempty" xml:"CreatedAt,omitempty"`
	Deletable         *bool     `json:"Deletable,omitempty" xml:"Deletable,omitempty"`
	DisplayTitle      *string   `json:"DisplayTitle,omitempty" xml:"DisplayTitle,omitempty"`
	DocCategory       *string   `json:"DocCategory,omitempty" xml:"DocCategory,omitempty"`
	DocumentId        *string   `json:"DocumentId,omitempty" xml:"DocumentId,omitempty"`
	Enabled           *bool     `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	ErrorCode         *string   `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	ErrorMessage      *string   `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	FileSize          *int64    `json:"FileSize,omitempty" xml:"FileSize,omitempty"`
	KeyTopics         []*string `json:"KeyTopics,omitempty" xml:"KeyTopics,omitempty" type:"Repeated"`
	// example:
	//
	// bkb_example001
	KnowledgeBaseId *string `json:"KnowledgeBaseId,omitempty" xml:"KnowledgeBaseId,omitempty"`
	// example:
	//
	// bkm_example001
	MaterialId       *string `json:"MaterialId,omitempty" xml:"MaterialId,omitempty"`
	OneLineSummary   *string `json:"OneLineSummary,omitempty" xml:"OneLineSummary,omitempty"`
	OriginalName     *string `json:"OriginalName,omitempty" xml:"OriginalName,omitempty"`
	ProjectId        *string `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	ReadyAt          *int64  `json:"ReadyAt,omitempty" xml:"ReadyAt,omitempty"`
	Status           *string `json:"Status,omitempty" xml:"Status,omitempty"`
	StatusMessage    *string `json:"StatusMessage,omitempty" xml:"StatusMessage,omitempty"`
	SummaryErrorCode *string `json:"SummaryErrorCode,omitempty" xml:"SummaryErrorCode,omitempty"`
	SummaryStatus    *string `json:"SummaryStatus,omitempty" xml:"SummaryStatus,omitempty"`
	UpdatedAt        *int64  `json:"UpdatedAt,omitempty" xml:"UpdatedAt,omitempty"`
}

func (s BrandKnowledgeDocument) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeDocument) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeDocument) GetContentSufficient() *bool {
	return s.ContentSufficient
}

func (s *BrandKnowledgeDocument) GetContentType() *string {
	return s.ContentType
}

func (s *BrandKnowledgeDocument) GetCreatedAt() *int64 {
	return s.CreatedAt
}

func (s *BrandKnowledgeDocument) GetDeletable() *bool {
	return s.Deletable
}

func (s *BrandKnowledgeDocument) GetDisplayTitle() *string {
	return s.DisplayTitle
}

func (s *BrandKnowledgeDocument) GetDocCategory() *string {
	return s.DocCategory
}

func (s *BrandKnowledgeDocument) GetDocumentId() *string {
	return s.DocumentId
}

func (s *BrandKnowledgeDocument) GetEnabled() *bool {
	return s.Enabled
}

func (s *BrandKnowledgeDocument) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *BrandKnowledgeDocument) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *BrandKnowledgeDocument) GetFileSize() *int64 {
	return s.FileSize
}

func (s *BrandKnowledgeDocument) GetKeyTopics() []*string {
	return s.KeyTopics
}

func (s *BrandKnowledgeDocument) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *BrandKnowledgeDocument) GetMaterialId() *string {
	return s.MaterialId
}

func (s *BrandKnowledgeDocument) GetOneLineSummary() *string {
	return s.OneLineSummary
}

func (s *BrandKnowledgeDocument) GetOriginalName() *string {
	return s.OriginalName
}

func (s *BrandKnowledgeDocument) GetProjectId() *string {
	return s.ProjectId
}

func (s *BrandKnowledgeDocument) GetReadyAt() *int64 {
	return s.ReadyAt
}

func (s *BrandKnowledgeDocument) GetStatus() *string {
	return s.Status
}

func (s *BrandKnowledgeDocument) GetStatusMessage() *string {
	return s.StatusMessage
}

func (s *BrandKnowledgeDocument) GetSummaryErrorCode() *string {
	return s.SummaryErrorCode
}

func (s *BrandKnowledgeDocument) GetSummaryStatus() *string {
	return s.SummaryStatus
}

func (s *BrandKnowledgeDocument) GetUpdatedAt() *int64 {
	return s.UpdatedAt
}

func (s *BrandKnowledgeDocument) SetContentSufficient(v bool) *BrandKnowledgeDocument {
	s.ContentSufficient = &v
	return s
}

func (s *BrandKnowledgeDocument) SetContentType(v string) *BrandKnowledgeDocument {
	s.ContentType = &v
	return s
}

func (s *BrandKnowledgeDocument) SetCreatedAt(v int64) *BrandKnowledgeDocument {
	s.CreatedAt = &v
	return s
}

func (s *BrandKnowledgeDocument) SetDeletable(v bool) *BrandKnowledgeDocument {
	s.Deletable = &v
	return s
}

func (s *BrandKnowledgeDocument) SetDisplayTitle(v string) *BrandKnowledgeDocument {
	s.DisplayTitle = &v
	return s
}

func (s *BrandKnowledgeDocument) SetDocCategory(v string) *BrandKnowledgeDocument {
	s.DocCategory = &v
	return s
}

func (s *BrandKnowledgeDocument) SetDocumentId(v string) *BrandKnowledgeDocument {
	s.DocumentId = &v
	return s
}

func (s *BrandKnowledgeDocument) SetEnabled(v bool) *BrandKnowledgeDocument {
	s.Enabled = &v
	return s
}

func (s *BrandKnowledgeDocument) SetErrorCode(v string) *BrandKnowledgeDocument {
	s.ErrorCode = &v
	return s
}

func (s *BrandKnowledgeDocument) SetErrorMessage(v string) *BrandKnowledgeDocument {
	s.ErrorMessage = &v
	return s
}

func (s *BrandKnowledgeDocument) SetFileSize(v int64) *BrandKnowledgeDocument {
	s.FileSize = &v
	return s
}

func (s *BrandKnowledgeDocument) SetKeyTopics(v []*string) *BrandKnowledgeDocument {
	s.KeyTopics = v
	return s
}

func (s *BrandKnowledgeDocument) SetKnowledgeBaseId(v string) *BrandKnowledgeDocument {
	s.KnowledgeBaseId = &v
	return s
}

func (s *BrandKnowledgeDocument) SetMaterialId(v string) *BrandKnowledgeDocument {
	s.MaterialId = &v
	return s
}

func (s *BrandKnowledgeDocument) SetOneLineSummary(v string) *BrandKnowledgeDocument {
	s.OneLineSummary = &v
	return s
}

func (s *BrandKnowledgeDocument) SetOriginalName(v string) *BrandKnowledgeDocument {
	s.OriginalName = &v
	return s
}

func (s *BrandKnowledgeDocument) SetProjectId(v string) *BrandKnowledgeDocument {
	s.ProjectId = &v
	return s
}

func (s *BrandKnowledgeDocument) SetReadyAt(v int64) *BrandKnowledgeDocument {
	s.ReadyAt = &v
	return s
}

func (s *BrandKnowledgeDocument) SetStatus(v string) *BrandKnowledgeDocument {
	s.Status = &v
	return s
}

func (s *BrandKnowledgeDocument) SetStatusMessage(v string) *BrandKnowledgeDocument {
	s.StatusMessage = &v
	return s
}

func (s *BrandKnowledgeDocument) SetSummaryErrorCode(v string) *BrandKnowledgeDocument {
	s.SummaryErrorCode = &v
	return s
}

func (s *BrandKnowledgeDocument) SetSummaryStatus(v string) *BrandKnowledgeDocument {
	s.SummaryStatus = &v
	return s
}

func (s *BrandKnowledgeDocument) SetUpdatedAt(v int64) *BrandKnowledgeDocument {
	s.UpdatedAt = &v
	return s
}

func (s *BrandKnowledgeDocument) Validate() error {
	return dara.Validate(s)
}

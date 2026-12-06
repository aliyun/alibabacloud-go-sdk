// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeWebsitePage interface {
	dara.Model
	String() string
	GoString() string
	SetCapturedAt(v string) *BrandKnowledgeWebsitePage
	GetCapturedAt() *string
	SetErrorMessage(v string) *BrandKnowledgeWebsitePage
	GetErrorMessage() *string
	SetExistingMaterialId(v string) *BrandKnowledgeWebsitePage
	GetExistingMaterialId() *string
	SetFinalUrl(v string) *BrandKnowledgeWebsitePage
	GetFinalUrl() *string
	SetImportErrorCode(v string) *BrandKnowledgeWebsitePage
	GetImportErrorCode() *string
	SetImportErrorMessage(v string) *BrandKnowledgeWebsitePage
	GetImportErrorMessage() *string
	SetImportStatus(v string) *BrandKnowledgeWebsitePage
	GetImportStatus() *string
	SetPageId(v string) *BrandKnowledgeWebsitePage
	GetPageId() *string
	SetStatus(v string) *BrandKnowledgeWebsitePage
	GetStatus() *string
	SetTitle(v string) *BrandKnowledgeWebsitePage
	GetTitle() *string
	SetUrl(v string) *BrandKnowledgeWebsitePage
	GetUrl() *string
}

type BrandKnowledgeWebsitePage struct {
	// The time when the web page was captured.
	//
	// example:
	//
	// 2026-11-26T08:00:00Z
	CapturedAt *string `json:"CapturedAt,omitempty" xml:"CapturedAt,omitempty"`
	// The description displayed when a failure occurs.
	//
	// example:
	//
	// Failed to fetch the web page
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// The ID of the existing material with the same URL in the same knowledge base.
	//
	// example:
	//
	// bkm_example001
	ExistingMaterialId *string `json:"ExistingMaterialId,omitempty" xml:"ExistingMaterialId,omitempty"`
	// The final web page address obtained after following redirects.
	//
	// example:
	//
	// https://example.com/company/about
	FinalUrl *string `json:"FinalUrl,omitempty" xml:"FinalUrl,omitempty"`
	// The business error code when a single-page import fails.
	//
	// example:
	//
	// BrandKnowledge.ImportFailed
	ImportErrorCode *string `json:"ImportErrorCode,omitempty" xml:"ImportErrorCode,omitempty"`
	// The description displayed when a single-page import fails.
	//
	// example:
	//
	// Material quota exceeded
	ImportErrorMessage *string `json:"ImportErrorMessage,omitempty" xml:"ImportErrorMessage,omitempty"`
	// The import status of the web page material.
	//
	// example:
	//
	// SUCCEEDED
	ImportStatus *string `json:"ImportStatus,omitempty" xml:"ImportStatus,omitempty"`
	// The ID of the web page in the collection batch.
	//
	// example:
	//
	// bwp_example001
	PageId *string `json:"PageId,omitempty" xml:"PageId,omitempty"`
	// The fetch result of the web page.
	//
	// example:
	//
	// READY
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The title of the web page or content.
	//
	// example:
	//
	// About Sample Technology
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
	// The original web page address.
	//
	// example:
	//
	// https://example.com/about
	Url *string `json:"Url,omitempty" xml:"Url,omitempty"`
}

func (s BrandKnowledgeWebsitePage) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeWebsitePage) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeWebsitePage) GetCapturedAt() *string {
	return s.CapturedAt
}

func (s *BrandKnowledgeWebsitePage) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *BrandKnowledgeWebsitePage) GetExistingMaterialId() *string {
	return s.ExistingMaterialId
}

func (s *BrandKnowledgeWebsitePage) GetFinalUrl() *string {
	return s.FinalUrl
}

func (s *BrandKnowledgeWebsitePage) GetImportErrorCode() *string {
	return s.ImportErrorCode
}

func (s *BrandKnowledgeWebsitePage) GetImportErrorMessage() *string {
	return s.ImportErrorMessage
}

func (s *BrandKnowledgeWebsitePage) GetImportStatus() *string {
	return s.ImportStatus
}

func (s *BrandKnowledgeWebsitePage) GetPageId() *string {
	return s.PageId
}

func (s *BrandKnowledgeWebsitePage) GetStatus() *string {
	return s.Status
}

func (s *BrandKnowledgeWebsitePage) GetTitle() *string {
	return s.Title
}

func (s *BrandKnowledgeWebsitePage) GetUrl() *string {
	return s.Url
}

func (s *BrandKnowledgeWebsitePage) SetCapturedAt(v string) *BrandKnowledgeWebsitePage {
	s.CapturedAt = &v
	return s
}

func (s *BrandKnowledgeWebsitePage) SetErrorMessage(v string) *BrandKnowledgeWebsitePage {
	s.ErrorMessage = &v
	return s
}

func (s *BrandKnowledgeWebsitePage) SetExistingMaterialId(v string) *BrandKnowledgeWebsitePage {
	s.ExistingMaterialId = &v
	return s
}

func (s *BrandKnowledgeWebsitePage) SetFinalUrl(v string) *BrandKnowledgeWebsitePage {
	s.FinalUrl = &v
	return s
}

func (s *BrandKnowledgeWebsitePage) SetImportErrorCode(v string) *BrandKnowledgeWebsitePage {
	s.ImportErrorCode = &v
	return s
}

func (s *BrandKnowledgeWebsitePage) SetImportErrorMessage(v string) *BrandKnowledgeWebsitePage {
	s.ImportErrorMessage = &v
	return s
}

func (s *BrandKnowledgeWebsitePage) SetImportStatus(v string) *BrandKnowledgeWebsitePage {
	s.ImportStatus = &v
	return s
}

func (s *BrandKnowledgeWebsitePage) SetPageId(v string) *BrandKnowledgeWebsitePage {
	s.PageId = &v
	return s
}

func (s *BrandKnowledgeWebsitePage) SetStatus(v string) *BrandKnowledgeWebsitePage {
	s.Status = &v
	return s
}

func (s *BrandKnowledgeWebsitePage) SetTitle(v string) *BrandKnowledgeWebsitePage {
	s.Title = &v
	return s
}

func (s *BrandKnowledgeWebsitePage) SetUrl(v string) *BrandKnowledgeWebsitePage {
	s.Url = &v
	return s
}

func (s *BrandKnowledgeWebsitePage) Validate() error {
	return dara.Validate(s)
}

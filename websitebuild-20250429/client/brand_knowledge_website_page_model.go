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
	// example:
	//
	// 2026-11-26T08:00:00Z
	CapturedAt *string `json:"CapturedAt,omitempty" xml:"CapturedAt,omitempty"`
	// example:
	//
	// 网页读取失败
	ErrorMessage *string `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	// example:
	//
	// bkm_example001
	ExistingMaterialId *string `json:"ExistingMaterialId,omitempty" xml:"ExistingMaterialId,omitempty"`
	// example:
	//
	// https://example.com/company/about
	FinalUrl *string `json:"FinalUrl,omitempty" xml:"FinalUrl,omitempty"`
	// example:
	//
	// BrandKnowledge.ImportFailed
	ImportErrorCode *string `json:"ImportErrorCode,omitempty" xml:"ImportErrorCode,omitempty"`
	// example:
	//
	// 资料额度已满
	ImportErrorMessage *string `json:"ImportErrorMessage,omitempty" xml:"ImportErrorMessage,omitempty"`
	// example:
	//
	// SUCCEEDED
	ImportStatus *string `json:"ImportStatus,omitempty" xml:"ImportStatus,omitempty"`
	// example:
	//
	// bwp_example001
	PageId *string `json:"PageId,omitempty" xml:"PageId,omitempty"`
	// example:
	//
	// READY
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// example:
	//
	// 关于示例科技
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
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

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeMaterial interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentDocumentId(v string) *BrandKnowledgeMaterial
	GetCurrentDocumentId() *string
	SetEnabled(v bool) *BrandKnowledgeMaterial
	GetEnabled() *bool
	SetImportErrorMessage(v string) *BrandKnowledgeMaterial
	GetImportErrorMessage() *string
	SetImportStatus(v string) *BrandKnowledgeMaterial
	GetImportStatus() *string
	SetKnowledgeBaseId(v string) *BrandKnowledgeMaterial
	GetKnowledgeBaseId() *string
	SetMaterialId(v string) *BrandKnowledgeMaterial
	GetMaterialId() *string
	SetName(v string) *BrandKnowledgeMaterial
	GetName() *string
	SetPendingDocumentId(v string) *BrandKnowledgeMaterial
	GetPendingDocumentId() *string
	SetSourceType(v string) *BrandKnowledgeMaterial
	GetSourceType() *string
	SetSourceUrl(v string) *BrandKnowledgeMaterial
	GetSourceUrl() *string
	SetStatus(v string) *BrandKnowledgeMaterial
	GetStatus() *string
	SetVersion(v int64) *BrandKnowledgeMaterial
	GetVersion() *int64
	SetWebsiteId(v string) *BrandKnowledgeMaterial
	GetWebsiteId() *string
}

type BrandKnowledgeMaterial struct {
	// The document ID of the current available version.
	//
	// example:
	//
	// bkd_example001
	CurrentDocumentId *string `json:"CurrentDocumentId,omitempty" xml:"CurrentDocumentId,omitempty"`
	// Specifies whether the material is enabled for retrieval.
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// The error message displayed when a single page fails to be imported.
	//
	// example:
	//
	// Material quota exceeded
	ImportErrorMessage *string `json:"ImportErrorMessage,omitempty" xml:"ImportErrorMessage,omitempty"`
	// The import status of the web material.
	//
	// example:
	//
	// SUCCEEDED
	ImportStatus *string `json:"ImportStatus,omitempty" xml:"ImportStatus,omitempty"`
	// The ID of the brand knowledge base.
	//
	// example:
	//
	// bkb_example001
	KnowledgeBaseId *string `json:"KnowledgeBaseId,omitempty" xml:"KnowledgeBaseId,omitempty"`
	// The ID of the brand material.
	//
	// example:
	//
	// bkm_example001
	MaterialId *string `json:"MaterialId,omitempty" xml:"MaterialId,omitempty"`
	// The name of the material.
	//
	// example:
	//
	// Official website product introduction
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The document ID of the new version being processed.
	//
	// example:
	//
	// bkd_example002
	PendingDocumentId *string `json:"PendingDocumentId,omitempty" xml:"PendingDocumentId,omitempty"`
	// The source type of the material.
	//
	// example:
	//
	// WEB
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
	// The source web address of the material.
	//
	// example:
	//
	// https://example.com/about
	SourceUrl *string `json:"SourceUrl,omitempty" xml:"SourceUrl,omitempty"`
	// The business status of the material.
	//
	// example:
	//
	// ACTIVE
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The version number of the record, which is used to detect concurrent modifications.
	//
	// example:
	//
	// 2
	Version *int64 `json:"Version,omitempty" xml:"Version,omitempty"`
	// The ID of the Wanxiaozhi site.
	//
	// example:
	//
	// WS20261126000000000001
	WebsiteId *string `json:"WebsiteId,omitempty" xml:"WebsiteId,omitempty"`
}

func (s BrandKnowledgeMaterial) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeMaterial) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeMaterial) GetCurrentDocumentId() *string {
	return s.CurrentDocumentId
}

func (s *BrandKnowledgeMaterial) GetEnabled() *bool {
	return s.Enabled
}

func (s *BrandKnowledgeMaterial) GetImportErrorMessage() *string {
	return s.ImportErrorMessage
}

func (s *BrandKnowledgeMaterial) GetImportStatus() *string {
	return s.ImportStatus
}

func (s *BrandKnowledgeMaterial) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *BrandKnowledgeMaterial) GetMaterialId() *string {
	return s.MaterialId
}

func (s *BrandKnowledgeMaterial) GetName() *string {
	return s.Name
}

func (s *BrandKnowledgeMaterial) GetPendingDocumentId() *string {
	return s.PendingDocumentId
}

func (s *BrandKnowledgeMaterial) GetSourceType() *string {
	return s.SourceType
}

func (s *BrandKnowledgeMaterial) GetSourceUrl() *string {
	return s.SourceUrl
}

func (s *BrandKnowledgeMaterial) GetStatus() *string {
	return s.Status
}

func (s *BrandKnowledgeMaterial) GetVersion() *int64 {
	return s.Version
}

func (s *BrandKnowledgeMaterial) GetWebsiteId() *string {
	return s.WebsiteId
}

func (s *BrandKnowledgeMaterial) SetCurrentDocumentId(v string) *BrandKnowledgeMaterial {
	s.CurrentDocumentId = &v
	return s
}

func (s *BrandKnowledgeMaterial) SetEnabled(v bool) *BrandKnowledgeMaterial {
	s.Enabled = &v
	return s
}

func (s *BrandKnowledgeMaterial) SetImportErrorMessage(v string) *BrandKnowledgeMaterial {
	s.ImportErrorMessage = &v
	return s
}

func (s *BrandKnowledgeMaterial) SetImportStatus(v string) *BrandKnowledgeMaterial {
	s.ImportStatus = &v
	return s
}

func (s *BrandKnowledgeMaterial) SetKnowledgeBaseId(v string) *BrandKnowledgeMaterial {
	s.KnowledgeBaseId = &v
	return s
}

func (s *BrandKnowledgeMaterial) SetMaterialId(v string) *BrandKnowledgeMaterial {
	s.MaterialId = &v
	return s
}

func (s *BrandKnowledgeMaterial) SetName(v string) *BrandKnowledgeMaterial {
	s.Name = &v
	return s
}

func (s *BrandKnowledgeMaterial) SetPendingDocumentId(v string) *BrandKnowledgeMaterial {
	s.PendingDocumentId = &v
	return s
}

func (s *BrandKnowledgeMaterial) SetSourceType(v string) *BrandKnowledgeMaterial {
	s.SourceType = &v
	return s
}

func (s *BrandKnowledgeMaterial) SetSourceUrl(v string) *BrandKnowledgeMaterial {
	s.SourceUrl = &v
	return s
}

func (s *BrandKnowledgeMaterial) SetStatus(v string) *BrandKnowledgeMaterial {
	s.Status = &v
	return s
}

func (s *BrandKnowledgeMaterial) SetVersion(v int64) *BrandKnowledgeMaterial {
	s.Version = &v
	return s
}

func (s *BrandKnowledgeMaterial) SetWebsiteId(v string) *BrandKnowledgeMaterial {
	s.WebsiteId = &v
	return s
}

func (s *BrandKnowledgeMaterial) Validate() error {
	return dara.Validate(s)
}

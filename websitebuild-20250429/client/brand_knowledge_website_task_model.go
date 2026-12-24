// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBrandKnowledgeWebsiteTask interface {
	dara.Model
	String() string
	GoString() string
	SetAnalysis(v *BrandKnowledgeProfileAnalysis) *BrandKnowledgeWebsiteTask
	GetAnalysis() *BrandKnowledgeProfileAnalysis
	SetAnalysisStatus(v string) *BrandKnowledgeWebsiteTask
	GetAnalysisStatus() *string
	SetBrandName(v string) *BrandKnowledgeWebsiteTask
	GetBrandName() *string
	SetCaptureScope(v string) *BrandKnowledgeWebsiteTask
	GetCaptureScope() *string
	SetDeadlineAt(v string) *BrandKnowledgeWebsiteTask
	GetDeadlineAt() *string
	SetDescription(v string) *BrandKnowledgeWebsiteTask
	GetDescription() *string
	SetErrorCode(v string) *BrandKnowledgeWebsiteTask
	GetErrorCode() *string
	SetErrorMessage(v string) *BrandKnowledgeWebsiteTask
	GetErrorMessage() *string
	SetEvidence(v []*BrandKnowledgeProfileEvidence) *BrandKnowledgeWebsiteTask
	GetEvidence() []*BrandKnowledgeProfileEvidence
	SetIdentifierList(v []*string) *BrandKnowledgeWebsiteTask
	GetIdentifierList() []*string
	SetImportStatus(v string) *BrandKnowledgeWebsiteTask
	GetImportStatus() *string
	SetKnowledgeBaseId(v string) *BrandKnowledgeWebsiteTask
	GetKnowledgeBaseId() *string
	SetLatestAnalysisStatus(v string) *BrandKnowledgeWebsiteTask
	GetLatestAnalysisStatus() *string
	SetLatestFetchStatus(v string) *BrandKnowledgeWebsiteTask
	GetLatestFetchStatus() *string
	SetLatestImportStatus(v string) *BrandKnowledgeWebsiteTask
	GetLatestImportStatus() *string
	SetPages(v []*BrandKnowledgeWebsitePage) *BrandKnowledgeWebsiteTask
	GetPages() []*BrandKnowledgeWebsitePage
	SetPhase(v string) *BrandKnowledgeWebsiteTask
	GetPhase() *string
	SetPlatformFallback(v bool) *BrandKnowledgeWebsiteTask
	GetPlatformFallback() *bool
	SetRefreshMaterialId(v string) *BrandKnowledgeWebsiteTask
	GetRefreshMaterialId() *string
	SetResearchJson(v string) *BrandKnowledgeWebsiteTask
	GetResearchJson() *string
	SetResearchReason(v string) *BrandKnowledgeWebsiteTask
	GetResearchReason() *string
	SetResearchStatus(v string) *BrandKnowledgeWebsiteTask
	GetResearchStatus() *string
	SetSourceDomainType(v string) *BrandKnowledgeWebsiteTask
	GetSourceDomainType() *string
	SetSourceUrl(v string) *BrandKnowledgeWebsiteTask
	GetSourceUrl() *string
	SetStatus(v string) *BrandKnowledgeWebsiteTask
	GetStatus() *string
	SetTaskId(v string) *BrandKnowledgeWebsiteTask
	GetTaskId() *string
}

type BrandKnowledgeWebsiteTask struct {
	Analysis *BrandKnowledgeProfileAnalysis `json:"Analysis,omitempty" xml:"Analysis,omitempty"`
	// example:
	//
	// SUCCEEDED
	AnalysisStatus *string `json:"AnalysisStatus,omitempty" xml:"AnalysisStatus,omitempty"`
	// example:
	//
	// 示例科技
	BrandName *string `json:"BrandName,omitempty" xml:"BrandName,omitempty"`
	// example:
	//
	// SPECIFIED_URLS
	CaptureScope *string `json:"CaptureScope,omitempty" xml:"CaptureScope,omitempty"`
	// example:
	//
	// 2026-12-11T04:00:00Z
	DeadlineAt *string `json:"DeadlineAt,omitempty" xml:"DeadlineAt,omitempty"`
	// example:
	//
	// 面向企业提供软件服务
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// example:
	//
	// GEO_BRAND_OFFICIAL_SITE_UNREADABLE
	ErrorCode *string `json:"ErrorCode,omitempty" xml:"ErrorCode,omitempty"`
	// example:
	//
	// 网页读取失败
	ErrorMessage *string                          `json:"ErrorMessage,omitempty" xml:"ErrorMessage,omitempty"`
	Evidence     []*BrandKnowledgeProfileEvidence `json:"Evidence,omitempty" xml:"Evidence,omitempty" type:"Repeated"`
	// example:
	//
	// ["示例科技"]
	IdentifierList []*string `json:"IdentifierList,omitempty" xml:"IdentifierList,omitempty" type:"Repeated"`
	// example:
	//
	// SUCCEEDED
	ImportStatus *string `json:"ImportStatus,omitempty" xml:"ImportStatus,omitempty"`
	// example:
	//
	// bkb_example001
	KnowledgeBaseId *string `json:"KnowledgeBaseId,omitempty" xml:"KnowledgeBaseId,omitempty"`
	// example:
	//
	// SUCCEEDED
	LatestAnalysisStatus *string `json:"LatestAnalysisStatus,omitempty" xml:"LatestAnalysisStatus,omitempty"`
	// example:
	//
	// SUCCEEDED
	LatestFetchStatus *string `json:"LatestFetchStatus,omitempty" xml:"LatestFetchStatus,omitempty"`
	// example:
	//
	// SUCCEEDED
	LatestImportStatus *string                      `json:"LatestImportStatus,omitempty" xml:"LatestImportStatus,omitempty"`
	Pages              []*BrandKnowledgeWebsitePage `json:"Pages,omitempty" xml:"Pages,omitempty" type:"Repeated"`
	// example:
	//
	// COMPLETE
	Phase            *string `json:"Phase,omitempty" xml:"Phase,omitempty"`
	PlatformFallback *bool   `json:"PlatformFallback,omitempty" xml:"PlatformFallback,omitempty"`
	// example:
	//
	// bkm_example001
	RefreshMaterialId *string `json:"RefreshMaterialId,omitempty" xml:"RefreshMaterialId,omitempty"`
	// example:
	//
	// {"brandName":"示例科技","description":"面向企业提供协同软件","competitors":[],"unknowns":[],"sourcePageIds":["page_example001"]}
	ResearchJson *string `json:"ResearchJson,omitempty" xml:"ResearchJson,omitempty"`
	// example:
	//
	// 已确认主营业务，暂未找到可核实的公司主体名称。
	ResearchReason *string `json:"ResearchReason,omitempty" xml:"ResearchReason,omitempty"`
	// example:
	//
	// PARTIAL
	ResearchStatus *string `json:"ResearchStatus,omitempty" xml:"ResearchStatus,omitempty"`
	// example:
	//
	// CUSTOM
	SourceDomainType *string `json:"SourceDomainType,omitempty" xml:"SourceDomainType,omitempty"`
	// example:
	//
	// https://example.com/about
	SourceUrl *string `json:"SourceUrl,omitempty" xml:"SourceUrl,omitempty"`
	// example:
	//
	// SUCCEEDED
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// example:
	//
	// bwb_example001
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s BrandKnowledgeWebsiteTask) String() string {
	return dara.Prettify(s)
}

func (s BrandKnowledgeWebsiteTask) GoString() string {
	return s.String()
}

func (s *BrandKnowledgeWebsiteTask) GetAnalysis() *BrandKnowledgeProfileAnalysis {
	return s.Analysis
}

func (s *BrandKnowledgeWebsiteTask) GetAnalysisStatus() *string {
	return s.AnalysisStatus
}

func (s *BrandKnowledgeWebsiteTask) GetBrandName() *string {
	return s.BrandName
}

func (s *BrandKnowledgeWebsiteTask) GetCaptureScope() *string {
	return s.CaptureScope
}

func (s *BrandKnowledgeWebsiteTask) GetDeadlineAt() *string {
	return s.DeadlineAt
}

func (s *BrandKnowledgeWebsiteTask) GetDescription() *string {
	return s.Description
}

func (s *BrandKnowledgeWebsiteTask) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *BrandKnowledgeWebsiteTask) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *BrandKnowledgeWebsiteTask) GetEvidence() []*BrandKnowledgeProfileEvidence {
	return s.Evidence
}

func (s *BrandKnowledgeWebsiteTask) GetIdentifierList() []*string {
	return s.IdentifierList
}

func (s *BrandKnowledgeWebsiteTask) GetImportStatus() *string {
	return s.ImportStatus
}

func (s *BrandKnowledgeWebsiteTask) GetKnowledgeBaseId() *string {
	return s.KnowledgeBaseId
}

func (s *BrandKnowledgeWebsiteTask) GetLatestAnalysisStatus() *string {
	return s.LatestAnalysisStatus
}

func (s *BrandKnowledgeWebsiteTask) GetLatestFetchStatus() *string {
	return s.LatestFetchStatus
}

func (s *BrandKnowledgeWebsiteTask) GetLatestImportStatus() *string {
	return s.LatestImportStatus
}

func (s *BrandKnowledgeWebsiteTask) GetPages() []*BrandKnowledgeWebsitePage {
	return s.Pages
}

func (s *BrandKnowledgeWebsiteTask) GetPhase() *string {
	return s.Phase
}

func (s *BrandKnowledgeWebsiteTask) GetPlatformFallback() *bool {
	return s.PlatformFallback
}

func (s *BrandKnowledgeWebsiteTask) GetRefreshMaterialId() *string {
	return s.RefreshMaterialId
}

func (s *BrandKnowledgeWebsiteTask) GetResearchJson() *string {
	return s.ResearchJson
}

func (s *BrandKnowledgeWebsiteTask) GetResearchReason() *string {
	return s.ResearchReason
}

func (s *BrandKnowledgeWebsiteTask) GetResearchStatus() *string {
	return s.ResearchStatus
}

func (s *BrandKnowledgeWebsiteTask) GetSourceDomainType() *string {
	return s.SourceDomainType
}

func (s *BrandKnowledgeWebsiteTask) GetSourceUrl() *string {
	return s.SourceUrl
}

func (s *BrandKnowledgeWebsiteTask) GetStatus() *string {
	return s.Status
}

func (s *BrandKnowledgeWebsiteTask) GetTaskId() *string {
	return s.TaskId
}

func (s *BrandKnowledgeWebsiteTask) SetAnalysis(v *BrandKnowledgeProfileAnalysis) *BrandKnowledgeWebsiteTask {
	s.Analysis = v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetAnalysisStatus(v string) *BrandKnowledgeWebsiteTask {
	s.AnalysisStatus = &v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetBrandName(v string) *BrandKnowledgeWebsiteTask {
	s.BrandName = &v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetCaptureScope(v string) *BrandKnowledgeWebsiteTask {
	s.CaptureScope = &v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetDeadlineAt(v string) *BrandKnowledgeWebsiteTask {
	s.DeadlineAt = &v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetDescription(v string) *BrandKnowledgeWebsiteTask {
	s.Description = &v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetErrorCode(v string) *BrandKnowledgeWebsiteTask {
	s.ErrorCode = &v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetErrorMessage(v string) *BrandKnowledgeWebsiteTask {
	s.ErrorMessage = &v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetEvidence(v []*BrandKnowledgeProfileEvidence) *BrandKnowledgeWebsiteTask {
	s.Evidence = v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetIdentifierList(v []*string) *BrandKnowledgeWebsiteTask {
	s.IdentifierList = v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetImportStatus(v string) *BrandKnowledgeWebsiteTask {
	s.ImportStatus = &v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetKnowledgeBaseId(v string) *BrandKnowledgeWebsiteTask {
	s.KnowledgeBaseId = &v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetLatestAnalysisStatus(v string) *BrandKnowledgeWebsiteTask {
	s.LatestAnalysisStatus = &v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetLatestFetchStatus(v string) *BrandKnowledgeWebsiteTask {
	s.LatestFetchStatus = &v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetLatestImportStatus(v string) *BrandKnowledgeWebsiteTask {
	s.LatestImportStatus = &v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetPages(v []*BrandKnowledgeWebsitePage) *BrandKnowledgeWebsiteTask {
	s.Pages = v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetPhase(v string) *BrandKnowledgeWebsiteTask {
	s.Phase = &v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetPlatformFallback(v bool) *BrandKnowledgeWebsiteTask {
	s.PlatformFallback = &v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetRefreshMaterialId(v string) *BrandKnowledgeWebsiteTask {
	s.RefreshMaterialId = &v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetResearchJson(v string) *BrandKnowledgeWebsiteTask {
	s.ResearchJson = &v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetResearchReason(v string) *BrandKnowledgeWebsiteTask {
	s.ResearchReason = &v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetResearchStatus(v string) *BrandKnowledgeWebsiteTask {
	s.ResearchStatus = &v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetSourceDomainType(v string) *BrandKnowledgeWebsiteTask {
	s.SourceDomainType = &v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetSourceUrl(v string) *BrandKnowledgeWebsiteTask {
	s.SourceUrl = &v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetStatus(v string) *BrandKnowledgeWebsiteTask {
	s.Status = &v
	return s
}

func (s *BrandKnowledgeWebsiteTask) SetTaskId(v string) *BrandKnowledgeWebsiteTask {
	s.TaskId = &v
	return s
}

func (s *BrandKnowledgeWebsiteTask) Validate() error {
	if s.Analysis != nil {
		if err := s.Analysis.Validate(); err != nil {
			return err
		}
	}
	if s.Evidence != nil {
		for _, item := range s.Evidence {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Pages != nil {
		for _, item := range s.Pages {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

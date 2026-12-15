// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAppWebsiteRequirementAnalysisForPartnerResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetModule(v *GetAppWebsiteRequirementAnalysisForPartnerResponseBodyModule) *GetAppWebsiteRequirementAnalysisForPartnerResponseBody
	GetModule() *GetAppWebsiteRequirementAnalysisForPartnerResponseBodyModule
	SetRequestId(v string) *GetAppWebsiteRequirementAnalysisForPartnerResponseBody
	GetRequestId() *string
}

type GetAppWebsiteRequirementAnalysisForPartnerResponseBody struct {
	// The website requirement analysis result, which includes the analysis status. When the analysis is complete, the requirement analysis content and input revision identifier are returned.
	Module *GetAppWebsiteRequirementAnalysisForPartnerResponseBodyModule `json:"Module,omitempty" xml:"Module,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 12345678-1234-1234-1234-123456789ABC
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetAppWebsiteRequirementAnalysisForPartnerResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAppWebsiteRequirementAnalysisForPartnerResponseBody) GoString() string {
	return s.String()
}

func (s *GetAppWebsiteRequirementAnalysisForPartnerResponseBody) GetModule() *GetAppWebsiteRequirementAnalysisForPartnerResponseBodyModule {
	return s.Module
}

func (s *GetAppWebsiteRequirementAnalysisForPartnerResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAppWebsiteRequirementAnalysisForPartnerResponseBody) SetModule(v *GetAppWebsiteRequirementAnalysisForPartnerResponseBodyModule) *GetAppWebsiteRequirementAnalysisForPartnerResponseBody {
	s.Module = v
	return s
}

func (s *GetAppWebsiteRequirementAnalysisForPartnerResponseBody) SetRequestId(v string) *GetAppWebsiteRequirementAnalysisForPartnerResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAppWebsiteRequirementAnalysisForPartnerResponseBody) Validate() error {
	if s.Module != nil {
		if err := s.Module.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetAppWebsiteRequirementAnalysisForPartnerResponseBodyModule struct {
	// The Markdown content of the website requirement analysis for the original customer website building conversation. This field is returned only when the status is READY.
	//
	// example:
	//
	// Build a corporate website to showcase products and contact information
	AnalysisDetail *string `json:"AnalysisDetail,omitempty" xml:"AnalysisDetail,omitempty"`
	// The analysis status. Valid values:
	//
	// - READY: The analysis is completed.
	//
	// - EMPTY: No customer history is available.
	//
	// - PENDING: The analysis is in progress. You can query the same instance later.
	//
	// - FAILED: The analysis failed.
	//
	// example:
	//
	// READY
	AnalysisStatus *string `json:"AnalysisStatus,omitempty" xml:"AnalysisStatus,omitempty"`
	// The customer input revision identifier. This field is returned only when the status is READY.
	//
	// example:
	//
	// rev-1
	InputRevision *string `json:"InputRevision,omitempty" xml:"InputRevision,omitempty"`
}

func (s GetAppWebsiteRequirementAnalysisForPartnerResponseBodyModule) String() string {
	return dara.Prettify(s)
}

func (s GetAppWebsiteRequirementAnalysisForPartnerResponseBodyModule) GoString() string {
	return s.String()
}

func (s *GetAppWebsiteRequirementAnalysisForPartnerResponseBodyModule) GetAnalysisDetail() *string {
	return s.AnalysisDetail
}

func (s *GetAppWebsiteRequirementAnalysisForPartnerResponseBodyModule) GetAnalysisStatus() *string {
	return s.AnalysisStatus
}

func (s *GetAppWebsiteRequirementAnalysisForPartnerResponseBodyModule) GetInputRevision() *string {
	return s.InputRevision
}

func (s *GetAppWebsiteRequirementAnalysisForPartnerResponseBodyModule) SetAnalysisDetail(v string) *GetAppWebsiteRequirementAnalysisForPartnerResponseBodyModule {
	s.AnalysisDetail = &v
	return s
}

func (s *GetAppWebsiteRequirementAnalysisForPartnerResponseBodyModule) SetAnalysisStatus(v string) *GetAppWebsiteRequirementAnalysisForPartnerResponseBodyModule {
	s.AnalysisStatus = &v
	return s
}

func (s *GetAppWebsiteRequirementAnalysisForPartnerResponseBodyModule) SetInputRevision(v string) *GetAppWebsiteRequirementAnalysisForPartnerResponseBodyModule {
	s.InputRevision = &v
	return s
}

func (s *GetAppWebsiteRequirementAnalysisForPartnerResponseBodyModule) Validate() error {
	return dara.Validate(s)
}

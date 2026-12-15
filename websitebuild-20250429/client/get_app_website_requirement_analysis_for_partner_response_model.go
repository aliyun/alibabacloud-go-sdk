// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAppWebsiteRequirementAnalysisForPartnerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAppWebsiteRequirementAnalysisForPartnerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAppWebsiteRequirementAnalysisForPartnerResponse
	GetStatusCode() *int32
	SetBody(v *GetAppWebsiteRequirementAnalysisForPartnerResponseBody) *GetAppWebsiteRequirementAnalysisForPartnerResponse
	GetBody() *GetAppWebsiteRequirementAnalysisForPartnerResponseBody
}

type GetAppWebsiteRequirementAnalysisForPartnerResponse struct {
	Headers    map[string]*string                                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAppWebsiteRequirementAnalysisForPartnerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAppWebsiteRequirementAnalysisForPartnerResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAppWebsiteRequirementAnalysisForPartnerResponse) GoString() string {
	return s.String()
}

func (s *GetAppWebsiteRequirementAnalysisForPartnerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAppWebsiteRequirementAnalysisForPartnerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAppWebsiteRequirementAnalysisForPartnerResponse) GetBody() *GetAppWebsiteRequirementAnalysisForPartnerResponseBody {
	return s.Body
}

func (s *GetAppWebsiteRequirementAnalysisForPartnerResponse) SetHeaders(v map[string]*string) *GetAppWebsiteRequirementAnalysisForPartnerResponse {
	s.Headers = v
	return s
}

func (s *GetAppWebsiteRequirementAnalysisForPartnerResponse) SetStatusCode(v int32) *GetAppWebsiteRequirementAnalysisForPartnerResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAppWebsiteRequirementAnalysisForPartnerResponse) SetBody(v *GetAppWebsiteRequirementAnalysisForPartnerResponseBody) *GetAppWebsiteRequirementAnalysisForPartnerResponse {
	s.Body = v
	return s
}

func (s *GetAppWebsiteRequirementAnalysisForPartnerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

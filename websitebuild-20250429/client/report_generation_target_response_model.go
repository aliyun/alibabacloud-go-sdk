// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReportGenerationTargetResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ReportGenerationTargetResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ReportGenerationTargetResponse
	GetStatusCode() *int32
	SetBody(v *ReportGenerationTargetResponseBody) *ReportGenerationTargetResponse
	GetBody() *ReportGenerationTargetResponseBody
}

type ReportGenerationTargetResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ReportGenerationTargetResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ReportGenerationTargetResponse) String() string {
	return dara.Prettify(s)
}

func (s ReportGenerationTargetResponse) GoString() string {
	return s.String()
}

func (s *ReportGenerationTargetResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ReportGenerationTargetResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ReportGenerationTargetResponse) GetBody() *ReportGenerationTargetResponseBody {
	return s.Body
}

func (s *ReportGenerationTargetResponse) SetHeaders(v map[string]*string) *ReportGenerationTargetResponse {
	s.Headers = v
	return s
}

func (s *ReportGenerationTargetResponse) SetStatusCode(v int32) *ReportGenerationTargetResponse {
	s.StatusCode = &v
	return s
}

func (s *ReportGenerationTargetResponse) SetBody(v *ReportGenerationTargetResponseBody) *ReportGenerationTargetResponse {
	s.Body = v
	return s
}

func (s *ReportGenerationTargetResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

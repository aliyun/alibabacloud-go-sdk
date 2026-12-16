// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitCspmAiReportResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitCspmAiReportResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitCspmAiReportResponse
	GetStatusCode() *int32
	SetBody(v *SubmitCspmAiReportResponseBody) *SubmitCspmAiReportResponse
	GetBody() *SubmitCspmAiReportResponseBody
}

type SubmitCspmAiReportResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitCspmAiReportResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitCspmAiReportResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitCspmAiReportResponse) GoString() string {
	return s.String()
}

func (s *SubmitCspmAiReportResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitCspmAiReportResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitCspmAiReportResponse) GetBody() *SubmitCspmAiReportResponseBody {
	return s.Body
}

func (s *SubmitCspmAiReportResponse) SetHeaders(v map[string]*string) *SubmitCspmAiReportResponse {
	s.Headers = v
	return s
}

func (s *SubmitCspmAiReportResponse) SetStatusCode(v int32) *SubmitCspmAiReportResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitCspmAiReportResponse) SetBody(v *SubmitCspmAiReportResponseBody) *SubmitCspmAiReportResponse {
	s.Body = v
	return s
}

func (s *SubmitCspmAiReportResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

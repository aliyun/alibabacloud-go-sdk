// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCspmAiReportExportInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetCspmAiReportExportInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetCspmAiReportExportInfoResponse
	GetStatusCode() *int32
	SetBody(v *GetCspmAiReportExportInfoResponseBody) *GetCspmAiReportExportInfoResponse
	GetBody() *GetCspmAiReportExportInfoResponseBody
}

type GetCspmAiReportExportInfoResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetCspmAiReportExportInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetCspmAiReportExportInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s GetCspmAiReportExportInfoResponse) GoString() string {
	return s.String()
}

func (s *GetCspmAiReportExportInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetCspmAiReportExportInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetCspmAiReportExportInfoResponse) GetBody() *GetCspmAiReportExportInfoResponseBody {
	return s.Body
}

func (s *GetCspmAiReportExportInfoResponse) SetHeaders(v map[string]*string) *GetCspmAiReportExportInfoResponse {
	s.Headers = v
	return s
}

func (s *GetCspmAiReportExportInfoResponse) SetStatusCode(v int32) *GetCspmAiReportExportInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *GetCspmAiReportExportInfoResponse) SetBody(v *GetCspmAiReportExportInfoResponseBody) *GetCspmAiReportExportInfoResponse {
	s.Body = v
	return s
}

func (s *GetCspmAiReportExportInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

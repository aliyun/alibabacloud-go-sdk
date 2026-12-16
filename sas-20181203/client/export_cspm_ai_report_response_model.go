// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExportCspmAiReportResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *ExportCspmAiReportResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *ExportCspmAiReportResponse
  GetStatusCode() *int32 
  SetBody(v *ExportCspmAiReportResponseBody) *ExportCspmAiReportResponse
  GetBody() *ExportCspmAiReportResponseBody 
}

type ExportCspmAiReportResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *ExportCspmAiReportResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ExportCspmAiReportResponse) String() string {
  return dara.Prettify(s)
}

func (s ExportCspmAiReportResponse) GoString() string {
  return s.String()
}

func (s *ExportCspmAiReportResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *ExportCspmAiReportResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *ExportCspmAiReportResponse) GetBody() *ExportCspmAiReportResponseBody  {
  return s.Body
}

func (s *ExportCspmAiReportResponse) SetHeaders(v map[string]*string) *ExportCspmAiReportResponse {
  s.Headers = v
  return s
}

func (s *ExportCspmAiReportResponse) SetStatusCode(v int32) *ExportCspmAiReportResponse {
  s.StatusCode = &v
  return s
}

func (s *ExportCspmAiReportResponse) SetBody(v *ExportCspmAiReportResponseBody) *ExportCspmAiReportResponse {
  s.Body = v
  return s
}

func (s *ExportCspmAiReportResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}


// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExportCspmAiReportRequest interface {
  dara.Model
  String() string
  GoString() string
  SetForce(v bool) *ExportCspmAiReportRequest
  GetForce() *bool 
  SetIdempotentKey(v string) *ExportCspmAiReportRequest
  GetIdempotentKey() *string 
  SetReportId(v string) *ExportCspmAiReportRequest
  GetReportId() *string 
}

type ExportCspmAiReportRequest struct {
  // Specifies whether to forcibly re-export the report. Default value: `false`.
  Force *bool `json:"Force,omitempty" xml:"Force,omitempty"`
  // The idempotency key.
  // 
  // example:
  // 
  // export-rpt-202605190001-001
  IdempotentKey *string `json:"IdempotentKey,omitempty" xml:"IdempotentKey,omitempty"`
  // The task ID of the CSPM AI report.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // rpt_202605190001
  ReportId *string `json:"ReportId,omitempty" xml:"ReportId,omitempty"`
}

func (s ExportCspmAiReportRequest) String() string {
  return dara.Prettify(s)
}

func (s ExportCspmAiReportRequest) GoString() string {
  return s.String()
}

func (s *ExportCspmAiReportRequest) GetForce() *bool  {
  return s.Force
}

func (s *ExportCspmAiReportRequest) GetIdempotentKey() *string  {
  return s.IdempotentKey
}

func (s *ExportCspmAiReportRequest) GetReportId() *string  {
  return s.ReportId
}

func (s *ExportCspmAiReportRequest) SetForce(v bool) *ExportCspmAiReportRequest {
  s.Force = &v
  return s
}

func (s *ExportCspmAiReportRequest) SetIdempotentKey(v string) *ExportCspmAiReportRequest {
  s.IdempotentKey = &v
  return s
}

func (s *ExportCspmAiReportRequest) SetReportId(v string) *ExportCspmAiReportRequest {
  s.ReportId = &v
  return s
}

func (s *ExportCspmAiReportRequest) Validate() error {
  return dara.Validate(s)
}


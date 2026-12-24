// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExportAlertRulesResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *ExportAlertRulesResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *ExportAlertRulesResponse
  GetStatusCode() *int32 
  SetBody(v *ExportAlertRulesResponseBody) *ExportAlertRulesResponse
  GetBody() *ExportAlertRulesResponseBody 
}

type ExportAlertRulesResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *ExportAlertRulesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ExportAlertRulesResponse) String() string {
  return dara.Prettify(s)
}

func (s ExportAlertRulesResponse) GoString() string {
  return s.String()
}

func (s *ExportAlertRulesResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *ExportAlertRulesResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *ExportAlertRulesResponse) GetBody() *ExportAlertRulesResponseBody  {
  return s.Body
}

func (s *ExportAlertRulesResponse) SetHeaders(v map[string]*string) *ExportAlertRulesResponse {
  s.Headers = v
  return s
}

func (s *ExportAlertRulesResponse) SetStatusCode(v int32) *ExportAlertRulesResponse {
  s.StatusCode = &v
  return s
}

func (s *ExportAlertRulesResponse) SetBody(v *ExportAlertRulesResponseBody) *ExportAlertRulesResponse {
  s.Body = v
  return s
}

func (s *ExportAlertRulesResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}


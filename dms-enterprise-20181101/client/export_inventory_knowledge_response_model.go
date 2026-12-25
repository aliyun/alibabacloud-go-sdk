// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExportInventoryKnowledgeResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *ExportInventoryKnowledgeResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *ExportInventoryKnowledgeResponse
  GetStatusCode() *int32 
  SetBody(v *ExportInventoryKnowledgeResponseBody) *ExportInventoryKnowledgeResponse
  GetBody() *ExportInventoryKnowledgeResponseBody 
}

type ExportInventoryKnowledgeResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *ExportInventoryKnowledgeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ExportInventoryKnowledgeResponse) String() string {
  return dara.Prettify(s)
}

func (s ExportInventoryKnowledgeResponse) GoString() string {
  return s.String()
}

func (s *ExportInventoryKnowledgeResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *ExportInventoryKnowledgeResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *ExportInventoryKnowledgeResponse) GetBody() *ExportInventoryKnowledgeResponseBody  {
  return s.Body
}

func (s *ExportInventoryKnowledgeResponse) SetHeaders(v map[string]*string) *ExportInventoryKnowledgeResponse {
  s.Headers = v
  return s
}

func (s *ExportInventoryKnowledgeResponse) SetStatusCode(v int32) *ExportInventoryKnowledgeResponse {
  s.StatusCode = &v
  return s
}

func (s *ExportInventoryKnowledgeResponse) SetBody(v *ExportInventoryKnowledgeResponseBody) *ExportInventoryKnowledgeResponse {
  s.Body = v
  return s
}

func (s *ExportInventoryKnowledgeResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}


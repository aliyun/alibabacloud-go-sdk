// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExportInventoryAssetResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *ExportInventoryAssetResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *ExportInventoryAssetResponse
  GetStatusCode() *int32 
  SetBody(v *ExportInventoryAssetResponseBody) *ExportInventoryAssetResponse
  GetBody() *ExportInventoryAssetResponseBody 
}

type ExportInventoryAssetResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *ExportInventoryAssetResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ExportInventoryAssetResponse) String() string {
  return dara.Prettify(s)
}

func (s ExportInventoryAssetResponse) GoString() string {
  return s.String()
}

func (s *ExportInventoryAssetResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *ExportInventoryAssetResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *ExportInventoryAssetResponse) GetBody() *ExportInventoryAssetResponseBody  {
  return s.Body
}

func (s *ExportInventoryAssetResponse) SetHeaders(v map[string]*string) *ExportInventoryAssetResponse {
  s.Headers = v
  return s
}

func (s *ExportInventoryAssetResponse) SetStatusCode(v int32) *ExportInventoryAssetResponse {
  s.StatusCode = &v
  return s
}

func (s *ExportInventoryAssetResponse) SetBody(v *ExportInventoryAssetResponseBody) *ExportInventoryAssetResponse {
  s.Body = v
  return s
}

func (s *ExportInventoryAssetResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}


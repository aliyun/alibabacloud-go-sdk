// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEditTableAssetInfoResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *EditTableAssetInfoResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *EditTableAssetInfoResponse
  GetStatusCode() *int32 
  SetBody(v *EditTableAssetInfoResponseBody) *EditTableAssetInfoResponse
  GetBody() *EditTableAssetInfoResponseBody 
}

type EditTableAssetInfoResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *EditTableAssetInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EditTableAssetInfoResponse) String() string {
  return dara.Prettify(s)
}

func (s EditTableAssetInfoResponse) GoString() string {
  return s.String()
}

func (s *EditTableAssetInfoResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *EditTableAssetInfoResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *EditTableAssetInfoResponse) GetBody() *EditTableAssetInfoResponseBody  {
  return s.Body
}

func (s *EditTableAssetInfoResponse) SetHeaders(v map[string]*string) *EditTableAssetInfoResponse {
  s.Headers = v
  return s
}

func (s *EditTableAssetInfoResponse) SetStatusCode(v int32) *EditTableAssetInfoResponse {
  s.StatusCode = &v
  return s
}

func (s *EditTableAssetInfoResponse) SetBody(v *EditTableAssetInfoResponseBody) *EditTableAssetInfoResponse {
  s.Body = v
  return s
}

func (s *EditTableAssetInfoResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}


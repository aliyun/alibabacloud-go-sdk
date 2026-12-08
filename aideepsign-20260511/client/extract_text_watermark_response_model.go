// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExtractTextWatermarkResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *ExtractTextWatermarkResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *ExtractTextWatermarkResponse
  GetStatusCode() *int32 
  SetBody(v *ExtractTextWatermarkResponseBody) *ExtractTextWatermarkResponse
  GetBody() *ExtractTextWatermarkResponseBody 
}

type ExtractTextWatermarkResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *ExtractTextWatermarkResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ExtractTextWatermarkResponse) String() string {
  return dara.Prettify(s)
}

func (s ExtractTextWatermarkResponse) GoString() string {
  return s.String()
}

func (s *ExtractTextWatermarkResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *ExtractTextWatermarkResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *ExtractTextWatermarkResponse) GetBody() *ExtractTextWatermarkResponseBody  {
  return s.Body
}

func (s *ExtractTextWatermarkResponse) SetHeaders(v map[string]*string) *ExtractTextWatermarkResponse {
  s.Headers = v
  return s
}

func (s *ExtractTextWatermarkResponse) SetStatusCode(v int32) *ExtractTextWatermarkResponse {
  s.StatusCode = &v
  return s
}

func (s *ExtractTextWatermarkResponse) SetBody(v *ExtractTextWatermarkResponseBody) *ExtractTextWatermarkResponse {
  s.Body = v
  return s
}

func (s *ExtractTextWatermarkResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}


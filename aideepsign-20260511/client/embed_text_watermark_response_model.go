// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEmbedTextWatermarkResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *EmbedTextWatermarkResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *EmbedTextWatermarkResponse
  GetStatusCode() *int32 
  SetBody(v *EmbedTextWatermarkResponseBody) *EmbedTextWatermarkResponse
  GetBody() *EmbedTextWatermarkResponseBody 
}

type EmbedTextWatermarkResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *EmbedTextWatermarkResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EmbedTextWatermarkResponse) String() string {
  return dara.Prettify(s)
}

func (s EmbedTextWatermarkResponse) GoString() string {
  return s.String()
}

func (s *EmbedTextWatermarkResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *EmbedTextWatermarkResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *EmbedTextWatermarkResponse) GetBody() *EmbedTextWatermarkResponseBody  {
  return s.Body
}

func (s *EmbedTextWatermarkResponse) SetHeaders(v map[string]*string) *EmbedTextWatermarkResponse {
  s.Headers = v
  return s
}

func (s *EmbedTextWatermarkResponse) SetStatusCode(v int32) *EmbedTextWatermarkResponse {
  s.StatusCode = &v
  return s
}

func (s *EmbedTextWatermarkResponse) SetBody(v *EmbedTextWatermarkResponseBody) *EmbedTextWatermarkResponse {
  s.Body = v
  return s
}

func (s *EmbedTextWatermarkResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}


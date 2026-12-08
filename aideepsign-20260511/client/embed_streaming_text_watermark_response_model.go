// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEmbedStreamingTextWatermarkResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *EmbedStreamingTextWatermarkResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *EmbedStreamingTextWatermarkResponse
  GetStatusCode() *int32 
  SetBody(v *EmbedStreamingTextWatermarkResponseBody) *EmbedStreamingTextWatermarkResponse
  GetBody() *EmbedStreamingTextWatermarkResponseBody 
}

type EmbedStreamingTextWatermarkResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *EmbedStreamingTextWatermarkResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EmbedStreamingTextWatermarkResponse) String() string {
  return dara.Prettify(s)
}

func (s EmbedStreamingTextWatermarkResponse) GoString() string {
  return s.String()
}

func (s *EmbedStreamingTextWatermarkResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *EmbedStreamingTextWatermarkResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *EmbedStreamingTextWatermarkResponse) GetBody() *EmbedStreamingTextWatermarkResponseBody  {
  return s.Body
}

func (s *EmbedStreamingTextWatermarkResponse) SetHeaders(v map[string]*string) *EmbedStreamingTextWatermarkResponse {
  s.Headers = v
  return s
}

func (s *EmbedStreamingTextWatermarkResponse) SetStatusCode(v int32) *EmbedStreamingTextWatermarkResponse {
  s.StatusCode = &v
  return s
}

func (s *EmbedStreamingTextWatermarkResponse) SetBody(v *EmbedStreamingTextWatermarkResponseBody) *EmbedStreamingTextWatermarkResponse {
  s.Body = v
  return s
}

func (s *EmbedStreamingTextWatermarkResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}


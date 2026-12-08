// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEmbedMultiChannelTextWatermarkResponse interface {
  dara.Model
  String() string
  GoString() string
  SetHeaders(v map[string]*string) *EmbedMultiChannelTextWatermarkResponse
  GetHeaders() map[string]*string 
  SetStatusCode(v int32) *EmbedMultiChannelTextWatermarkResponse
  GetStatusCode() *int32 
  SetBody(v *EmbedMultiChannelTextWatermarkResponseBody) *EmbedMultiChannelTextWatermarkResponse
  GetBody() *EmbedMultiChannelTextWatermarkResponseBody 
}

type EmbedMultiChannelTextWatermarkResponse struct {
  Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
  StatusCode *int32 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
  Body *EmbedMultiChannelTextWatermarkResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s EmbedMultiChannelTextWatermarkResponse) String() string {
  return dara.Prettify(s)
}

func (s EmbedMultiChannelTextWatermarkResponse) GoString() string {
  return s.String()
}

func (s *EmbedMultiChannelTextWatermarkResponse) GetHeaders() map[string]*string  {
  return s.Headers
}

func (s *EmbedMultiChannelTextWatermarkResponse) GetStatusCode() *int32  {
  return s.StatusCode
}

func (s *EmbedMultiChannelTextWatermarkResponse) GetBody() *EmbedMultiChannelTextWatermarkResponseBody  {
  return s.Body
}

func (s *EmbedMultiChannelTextWatermarkResponse) SetHeaders(v map[string]*string) *EmbedMultiChannelTextWatermarkResponse {
  s.Headers = v
  return s
}

func (s *EmbedMultiChannelTextWatermarkResponse) SetStatusCode(v int32) *EmbedMultiChannelTextWatermarkResponse {
  s.StatusCode = &v
  return s
}

func (s *EmbedMultiChannelTextWatermarkResponse) SetBody(v *EmbedMultiChannelTextWatermarkResponseBody) *EmbedMultiChannelTextWatermarkResponse {
  s.Body = v
  return s
}

func (s *EmbedMultiChannelTextWatermarkResponse) Validate() error {
  if s.Body != nil {
    if err := s.Body.Validate(); err != nil {
      return err
    }
  }
  return nil
}


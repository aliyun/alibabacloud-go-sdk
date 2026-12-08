// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEmbedTextWatermarkRequest interface {
  dara.Model
  String() string
  GoString() string
  SetContent(v string) *EmbedTextWatermarkRequest
  GetContent() *string 
}

type EmbedTextWatermarkRequest struct {
  // The Base64-encoded UTF-8 text. The maximum size is 64 KiB based on the decoded raw UTF-8 bytes.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 5paH5q2j...
  Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
}

func (s EmbedTextWatermarkRequest) String() string {
  return dara.Prettify(s)
}

func (s EmbedTextWatermarkRequest) GoString() string {
  return s.String()
}

func (s *EmbedTextWatermarkRequest) GetContent() *string  {
  return s.Content
}

func (s *EmbedTextWatermarkRequest) SetContent(v string) *EmbedTextWatermarkRequest {
  s.Content = &v
  return s
}

func (s *EmbedTextWatermarkRequest) Validate() error {
  return dara.Validate(s)
}


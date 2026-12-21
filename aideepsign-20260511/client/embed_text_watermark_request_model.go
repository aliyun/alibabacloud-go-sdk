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
  SetSubkey(v string) *EmbedTextWatermarkRequest
  GetSubkey() *string 
}

type EmbedTextWatermarkRequest struct {
  // The Base64-encoded UTF-8 text. The maximum size of the decoded raw UTF-8 bytes is 64 KiB.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 5paH5q2j...
  Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
  // The optional custom key, which must be 4 to 128 characters in length and can contain only letters, digits, and hyphens. Underscores are not allowed. If this parameter is not specified, the server automatically assigns a key based on the tenant. The same key must be used for embedding and extraction to ensure successful detection.
  // 
  // example:
  // 
  // my-team-key-01
  Subkey *string `json:"Subkey,omitempty" xml:"Subkey,omitempty"`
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

func (s *EmbedTextWatermarkRequest) GetSubkey() *string  {
  return s.Subkey
}

func (s *EmbedTextWatermarkRequest) SetContent(v string) *EmbedTextWatermarkRequest {
  s.Content = &v
  return s
}

func (s *EmbedTextWatermarkRequest) SetSubkey(v string) *EmbedTextWatermarkRequest {
  s.Subkey = &v
  return s
}

func (s *EmbedTextWatermarkRequest) Validate() error {
  return dara.Validate(s)
}


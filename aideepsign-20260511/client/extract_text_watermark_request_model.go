// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExtractTextWatermarkRequest interface {
  dara.Model
  String() string
  GoString() string
  SetFromStart(v bool) *ExtractTextWatermarkRequest
  GetFromStart() *bool 
  SetSubkey(v string) *ExtractTextWatermarkRequest
  GetSubkey() *string 
  SetText(v string) *ExtractTextWatermarkRequest
  GetText() *string 
}

type ExtractTextWatermarkRequest struct {
  // Specifies whether to start scanning from the beginning of the text.
  // 
  // example:
  // 
  // true
  FromStart *bool `json:"FromStart,omitempty" xml:"FromStart,omitempty"`
  // The optional custom key. The key must be 4 to 128 characters in length and can contain letters, digits, and hyphens (-). Underscores are not allowed. If this parameter is not specified, the server automatically assigns a key based on the tenant. The same key must be used for embedding and extraction to detect the watermark.
  // 
  // example:
  // 
  // my-team-key-01
  Subkey *string `json:"Subkey,omitempty" xml:"Subkey,omitempty"`
  // The Base64-encoded UTF-8 text to check. The maximum size is 260 KiB based on the decoded raw UTF-8 byte count.
  // 
  // This parameter is required.
  // 
  // example:
  // 
  // 5paH5q2j...
  Text *string `json:"Text,omitempty" xml:"Text,omitempty"`
}

func (s ExtractTextWatermarkRequest) String() string {
  return dara.Prettify(s)
}

func (s ExtractTextWatermarkRequest) GoString() string {
  return s.String()
}

func (s *ExtractTextWatermarkRequest) GetFromStart() *bool  {
  return s.FromStart
}

func (s *ExtractTextWatermarkRequest) GetSubkey() *string  {
  return s.Subkey
}

func (s *ExtractTextWatermarkRequest) GetText() *string  {
  return s.Text
}

func (s *ExtractTextWatermarkRequest) SetFromStart(v bool) *ExtractTextWatermarkRequest {
  s.FromStart = &v
  return s
}

func (s *ExtractTextWatermarkRequest) SetSubkey(v string) *ExtractTextWatermarkRequest {
  s.Subkey = &v
  return s
}

func (s *ExtractTextWatermarkRequest) SetText(v string) *ExtractTextWatermarkRequest {
  s.Text = &v
  return s
}

func (s *ExtractTextWatermarkRequest) Validate() error {
  return dara.Validate(s)
}


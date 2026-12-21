// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEmbedMultiChannelTextWatermarkRequest interface {
  dara.Model
  String() string
  GoString() string
  SetContent(v string) *EmbedMultiChannelTextWatermarkRequest
  GetContent() *string 
  SetPrompt(v string) *EmbedMultiChannelTextWatermarkRequest
  GetPrompt() *string 
  SetReasoningContent(v string) *EmbedMultiChannelTextWatermarkRequest
  GetReasoningContent() *string 
  SetSubkey(v string) *EmbedMultiChannelTextWatermarkRequest
  GetSubkey() *string 
}

type EmbedMultiChannelTextWatermarkRequest struct {
  // The **Base64-encoded content channel**. At least one of the three channels must be non-empty.
  // 
  // example:
  // 
  // 5paH5q2j...
  Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
  // The **Base64-encoded prompt channel**.
  // 
  // example:
  // 
  // 6K+35L2c...
  Prompt *string `json:"Prompt,omitempty" xml:"Prompt,omitempty"`
  // The **Base64-encoded reasoning channel**.
  // 
  // example:
  // 
  // 5oCn6YeP...
  ReasoningContent *string `json:"ReasoningContent,omitempty" xml:"ReasoningContent,omitempty"`
  // The optional custom key, which must be 4 to 128 characters in length and can contain letters, digits, and hyphens (-). Underscores are not allowed. If this parameter is not specified, the server automatically assigns a key based on the tenant. The same key must be used for embedding and extraction to successfully detect the watermark.
  // 
  // example:
  // 
  // my-team-key-01
  Subkey *string `json:"Subkey,omitempty" xml:"Subkey,omitempty"`
}

func (s EmbedMultiChannelTextWatermarkRequest) String() string {
  return dara.Prettify(s)
}

func (s EmbedMultiChannelTextWatermarkRequest) GoString() string {
  return s.String()
}

func (s *EmbedMultiChannelTextWatermarkRequest) GetContent() *string  {
  return s.Content
}

func (s *EmbedMultiChannelTextWatermarkRequest) GetPrompt() *string  {
  return s.Prompt
}

func (s *EmbedMultiChannelTextWatermarkRequest) GetReasoningContent() *string  {
  return s.ReasoningContent
}

func (s *EmbedMultiChannelTextWatermarkRequest) GetSubkey() *string  {
  return s.Subkey
}

func (s *EmbedMultiChannelTextWatermarkRequest) SetContent(v string) *EmbedMultiChannelTextWatermarkRequest {
  s.Content = &v
  return s
}

func (s *EmbedMultiChannelTextWatermarkRequest) SetPrompt(v string) *EmbedMultiChannelTextWatermarkRequest {
  s.Prompt = &v
  return s
}

func (s *EmbedMultiChannelTextWatermarkRequest) SetReasoningContent(v string) *EmbedMultiChannelTextWatermarkRequest {
  s.ReasoningContent = &v
  return s
}

func (s *EmbedMultiChannelTextWatermarkRequest) SetSubkey(v string) *EmbedMultiChannelTextWatermarkRequest {
  s.Subkey = &v
  return s
}

func (s *EmbedMultiChannelTextWatermarkRequest) Validate() error {
  return dara.Validate(s)
}


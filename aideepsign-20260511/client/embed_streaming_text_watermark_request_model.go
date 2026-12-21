// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEmbedStreamingTextWatermarkRequest interface {
  dara.Model
  String() string
  GoString() string
  SetContent(v string) *EmbedStreamingTextWatermarkRequest
  GetContent() *string 
  SetContentCommittedBytes(v int64) *EmbedStreamingTextWatermarkRequest
  GetContentCommittedBytes() *int64 
  SetIsFinal(v bool) *EmbedStreamingTextWatermarkRequest
  GetIsFinal() *bool 
  SetPrompt(v string) *EmbedStreamingTextWatermarkRequest
  GetPrompt() *string 
  SetReasoningClosed(v bool) *EmbedStreamingTextWatermarkRequest
  GetReasoningClosed() *bool 
  SetReasoningCommittedBytes(v int64) *EmbedStreamingTextWatermarkRequest
  GetReasoningCommittedBytes() *int64 
  SetReasoningContent(v string) *EmbedStreamingTextWatermarkRequest
  GetReasoningContent() *string 
  SetSubkey(v string) *EmbedStreamingTextWatermarkRequest
  GetSubkey() *string 
  SetWatermarkedContent(v string) *EmbedStreamingTextWatermarkRequest
  GetWatermarkedContent() *string 
  SetWatermarkedReasoningContent(v string) *EmbedStreamingTextWatermarkRequest
  GetWatermarkedReasoningContent() *string 
}

type EmbedStreamingTextWatermarkRequest struct {
  // The cumulative original body text up to the current point, encoded in Base64. At least one of this parameter and ReasoningContent must be non-empty. The total size of all decoded text must be less than or equal to 256 KiB.
  // 
  // example:
  // 
  // 5paH5q2j...
  Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
  // The body text cursor from the previous frame response. Set this parameter to 0 for the first frame.
  // 
  // example:
  // 
  // 1024
  ContentCommittedBytes *int64 `json:"ContentCommittedBytes,omitempty" xml:"ContentCommittedBytes,omitempty"`
  // Specifies whether this is the final frame. Set this parameter to true for the final frame so that the algorithm finalizes and flushes all buffered content.
  // 
  // example:
  // 
  // false
  IsFinal *bool `json:"IsFinal,omitempty" xml:"IsFinal,omitempty"`
  // The prompt, encoded in Base64. The size must be less than or equal to 64 KiB. The value must be identical to the first frame in every subsequent frame.
  // 
  // example:
  // 
  // 6K+35L2c...
  Prompt *string `json:"Prompt,omitempty" xml:"Prompt,omitempty"`
  // The reasoning finalization flag from the previous frame response. Pass this value back exactly as received in each frame. Set this parameter to false for the first frame.
  // 
  // example:
  // 
  // false
  ReasoningClosed *bool `json:"ReasoningClosed,omitempty" xml:"ReasoningClosed,omitempty"`
  // The reasoning cursor from the previous frame response. Set this parameter to 0 for the first frame.
  // 
  // example:
  // 
  // 4096
  ReasoningCommittedBytes *int64 `json:"ReasoningCommittedBytes,omitempty" xml:"ReasoningCommittedBytes,omitempty"`
  // The cumulative original reasoning text up to the current point, encoded in Base64.
  // 
  // example:
  // 
  // 5oCn6YeP...
  ReasoningContent *string `json:"ReasoningContent,omitempty" xml:"ReasoningContent,omitempty"`
  // The optional custom subkey. The key must be 4 to 128 characters in length and can contain letters, digits, and hyphens (-). Underscores are not allowed. If you do not specify this parameter, the server automatically assigns a key based on the tenant. You must use the same key for embedding and extraction to successfully detect the watermark.
  // 
  // example:
  // 
  // my-team-key-01
  Subkey *string `json:"Subkey,omitempty" xml:"Subkey,omitempty"`
  // The cumulative watermarked body text from the previous frame response. Pass this value back exactly as received. Leave it empty for the first frame. The size must be less than or equal to 260 KiB.
  // 
  // example:
  // 
  // ...
  WatermarkedContent *string `json:"WatermarkedContent,omitempty" xml:"WatermarkedContent,omitempty"`
  // The cumulative watermarked reasoning text from the previous frame response. Pass this value back exactly as received. Leave it empty for the first frame.
  // 
  // example:
  // 
  // ...
  WatermarkedReasoningContent *string `json:"WatermarkedReasoningContent,omitempty" xml:"WatermarkedReasoningContent,omitempty"`
}

func (s EmbedStreamingTextWatermarkRequest) String() string {
  return dara.Prettify(s)
}

func (s EmbedStreamingTextWatermarkRequest) GoString() string {
  return s.String()
}

func (s *EmbedStreamingTextWatermarkRequest) GetContent() *string  {
  return s.Content
}

func (s *EmbedStreamingTextWatermarkRequest) GetContentCommittedBytes() *int64  {
  return s.ContentCommittedBytes
}

func (s *EmbedStreamingTextWatermarkRequest) GetIsFinal() *bool  {
  return s.IsFinal
}

func (s *EmbedStreamingTextWatermarkRequest) GetPrompt() *string  {
  return s.Prompt
}

func (s *EmbedStreamingTextWatermarkRequest) GetReasoningClosed() *bool  {
  return s.ReasoningClosed
}

func (s *EmbedStreamingTextWatermarkRequest) GetReasoningCommittedBytes() *int64  {
  return s.ReasoningCommittedBytes
}

func (s *EmbedStreamingTextWatermarkRequest) GetReasoningContent() *string  {
  return s.ReasoningContent
}

func (s *EmbedStreamingTextWatermarkRequest) GetSubkey() *string  {
  return s.Subkey
}

func (s *EmbedStreamingTextWatermarkRequest) GetWatermarkedContent() *string  {
  return s.WatermarkedContent
}

func (s *EmbedStreamingTextWatermarkRequest) GetWatermarkedReasoningContent() *string  {
  return s.WatermarkedReasoningContent
}

func (s *EmbedStreamingTextWatermarkRequest) SetContent(v string) *EmbedStreamingTextWatermarkRequest {
  s.Content = &v
  return s
}

func (s *EmbedStreamingTextWatermarkRequest) SetContentCommittedBytes(v int64) *EmbedStreamingTextWatermarkRequest {
  s.ContentCommittedBytes = &v
  return s
}

func (s *EmbedStreamingTextWatermarkRequest) SetIsFinal(v bool) *EmbedStreamingTextWatermarkRequest {
  s.IsFinal = &v
  return s
}

func (s *EmbedStreamingTextWatermarkRequest) SetPrompt(v string) *EmbedStreamingTextWatermarkRequest {
  s.Prompt = &v
  return s
}

func (s *EmbedStreamingTextWatermarkRequest) SetReasoningClosed(v bool) *EmbedStreamingTextWatermarkRequest {
  s.ReasoningClosed = &v
  return s
}

func (s *EmbedStreamingTextWatermarkRequest) SetReasoningCommittedBytes(v int64) *EmbedStreamingTextWatermarkRequest {
  s.ReasoningCommittedBytes = &v
  return s
}

func (s *EmbedStreamingTextWatermarkRequest) SetReasoningContent(v string) *EmbedStreamingTextWatermarkRequest {
  s.ReasoningContent = &v
  return s
}

func (s *EmbedStreamingTextWatermarkRequest) SetSubkey(v string) *EmbedStreamingTextWatermarkRequest {
  s.Subkey = &v
  return s
}

func (s *EmbedStreamingTextWatermarkRequest) SetWatermarkedContent(v string) *EmbedStreamingTextWatermarkRequest {
  s.WatermarkedContent = &v
  return s
}

func (s *EmbedStreamingTextWatermarkRequest) SetWatermarkedReasoningContent(v string) *EmbedStreamingTextWatermarkRequest {
  s.WatermarkedReasoningContent = &v
  return s
}

func (s *EmbedStreamingTextWatermarkRequest) Validate() error {
  return dara.Validate(s)
}


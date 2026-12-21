// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEmbedMultiChannelTextWatermarkResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetCode(v string) *EmbedMultiChannelTextWatermarkResponseBody
  GetCode() *string 
  SetContent(v string) *EmbedMultiChannelTextWatermarkResponseBody
  GetContent() *string 
  SetContentCommittedBytes(v int64) *EmbedMultiChannelTextWatermarkResponseBody
  GetContentCommittedBytes() *int64 
  SetContentWatermarked(v bool) *EmbedMultiChannelTextWatermarkResponseBody
  GetContentWatermarked() *bool 
  SetHttpStatusCode(v string) *EmbedMultiChannelTextWatermarkResponseBody
  GetHttpStatusCode() *string 
  SetMessage(v string) *EmbedMultiChannelTextWatermarkResponseBody
  GetMessage() *string 
  SetReasoningCommittedBytes(v int64) *EmbedMultiChannelTextWatermarkResponseBody
  GetReasoningCommittedBytes() *int64 
  SetReasoningContent(v string) *EmbedMultiChannelTextWatermarkResponseBody
  GetReasoningContent() *string 
  SetReasoningWatermarked(v bool) *EmbedMultiChannelTextWatermarkResponseBody
  GetReasoningWatermarked() *bool 
  SetRequestId(v string) *EmbedMultiChannelTextWatermarkResponseBody
  GetRequestId() *string 
  SetSuccess(v bool) *EmbedMultiChannelTextWatermarkResponseBody
  GetSuccess() *bool 
}

type EmbedMultiChannelTextWatermarkResponseBody struct {
  // The business error code. "OK" is returned if the request is successful.
  // 
  // example:
  // 
  // OK
  Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
  // The watermarked content channel. The value is Base64-encoded UTF-8 text and must be decoded before publishing.
  // 
  // example:
  // 
  // 5paH5q2j...
  Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
  // The number of committed bytes in the content channel.
  // 
  // example:
  // 
  // 1024
  ContentCommittedBytes *int64 `json:"ContentCommittedBytes,omitempty" xml:"ContentCommittedBytes,omitempty"`
  // Indicates whether the content channel was actually watermarked.
  // 
  // example:
  // 
  // true
  ContentWatermarked *bool `json:"ContentWatermarked,omitempty" xml:"ContentWatermarked,omitempty"`
  // The HTTP status code. A value of 200 is returned if the request is successful.
  // 
  // example:
  // 
  // 200
  HttpStatusCode *string `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
  // The request-level description or error cause. For extraction operations, this provides the determination description when the request is successful.
  // 
  // example:
  // 
  // success
  Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
  // The number of committed bytes in the reasoning channel.
  // 
  // example:
  // 
  // 4096
  ReasoningCommittedBytes *int64 `json:"ReasoningCommittedBytes,omitempty" xml:"ReasoningCommittedBytes,omitempty"`
  // The watermarked reasoning channel. The value is Base64-encoded UTF-8 text.
  // 
  // example:
  // 
  // 5oCn6YeP...
  ReasoningContent *string `json:"ReasoningContent,omitempty" xml:"ReasoningContent,omitempty"`
  // Indicates whether the reasoning channel was actually watermarked.
  // 
  // example:
  // 
  // true
  ReasoningWatermarked *bool `json:"ReasoningWatermarked,omitempty" xml:"ReasoningWatermarked,omitempty"`
  // The **request ID**.
  // 
  // example:
  // 
  // A1B2C3D4-E5F6-7890-ABCD-EF1234567890
  RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
  // **Indicates whether the request is successful**.
  // 
  // example:
  // 
  // true
  Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s EmbedMultiChannelTextWatermarkResponseBody) String() string {
  return dara.Prettify(s)
}

func (s EmbedMultiChannelTextWatermarkResponseBody) GoString() string {
  return s.String()
}

func (s *EmbedMultiChannelTextWatermarkResponseBody) GetCode() *string  {
  return s.Code
}

func (s *EmbedMultiChannelTextWatermarkResponseBody) GetContent() *string  {
  return s.Content
}

func (s *EmbedMultiChannelTextWatermarkResponseBody) GetContentCommittedBytes() *int64  {
  return s.ContentCommittedBytes
}

func (s *EmbedMultiChannelTextWatermarkResponseBody) GetContentWatermarked() *bool  {
  return s.ContentWatermarked
}

func (s *EmbedMultiChannelTextWatermarkResponseBody) GetHttpStatusCode() *string  {
  return s.HttpStatusCode
}

func (s *EmbedMultiChannelTextWatermarkResponseBody) GetMessage() *string  {
  return s.Message
}

func (s *EmbedMultiChannelTextWatermarkResponseBody) GetReasoningCommittedBytes() *int64  {
  return s.ReasoningCommittedBytes
}

func (s *EmbedMultiChannelTextWatermarkResponseBody) GetReasoningContent() *string  {
  return s.ReasoningContent
}

func (s *EmbedMultiChannelTextWatermarkResponseBody) GetReasoningWatermarked() *bool  {
  return s.ReasoningWatermarked
}

func (s *EmbedMultiChannelTextWatermarkResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *EmbedMultiChannelTextWatermarkResponseBody) GetSuccess() *bool  {
  return s.Success
}

func (s *EmbedMultiChannelTextWatermarkResponseBody) SetCode(v string) *EmbedMultiChannelTextWatermarkResponseBody {
  s.Code = &v
  return s
}

func (s *EmbedMultiChannelTextWatermarkResponseBody) SetContent(v string) *EmbedMultiChannelTextWatermarkResponseBody {
  s.Content = &v
  return s
}

func (s *EmbedMultiChannelTextWatermarkResponseBody) SetContentCommittedBytes(v int64) *EmbedMultiChannelTextWatermarkResponseBody {
  s.ContentCommittedBytes = &v
  return s
}

func (s *EmbedMultiChannelTextWatermarkResponseBody) SetContentWatermarked(v bool) *EmbedMultiChannelTextWatermarkResponseBody {
  s.ContentWatermarked = &v
  return s
}

func (s *EmbedMultiChannelTextWatermarkResponseBody) SetHttpStatusCode(v string) *EmbedMultiChannelTextWatermarkResponseBody {
  s.HttpStatusCode = &v
  return s
}

func (s *EmbedMultiChannelTextWatermarkResponseBody) SetMessage(v string) *EmbedMultiChannelTextWatermarkResponseBody {
  s.Message = &v
  return s
}

func (s *EmbedMultiChannelTextWatermarkResponseBody) SetReasoningCommittedBytes(v int64) *EmbedMultiChannelTextWatermarkResponseBody {
  s.ReasoningCommittedBytes = &v
  return s
}

func (s *EmbedMultiChannelTextWatermarkResponseBody) SetReasoningContent(v string) *EmbedMultiChannelTextWatermarkResponseBody {
  s.ReasoningContent = &v
  return s
}

func (s *EmbedMultiChannelTextWatermarkResponseBody) SetReasoningWatermarked(v bool) *EmbedMultiChannelTextWatermarkResponseBody {
  s.ReasoningWatermarked = &v
  return s
}

func (s *EmbedMultiChannelTextWatermarkResponseBody) SetRequestId(v string) *EmbedMultiChannelTextWatermarkResponseBody {
  s.RequestId = &v
  return s
}

func (s *EmbedMultiChannelTextWatermarkResponseBody) SetSuccess(v bool) *EmbedMultiChannelTextWatermarkResponseBody {
  s.Success = &v
  return s
}

func (s *EmbedMultiChannelTextWatermarkResponseBody) Validate() error {
  return dara.Validate(s)
}


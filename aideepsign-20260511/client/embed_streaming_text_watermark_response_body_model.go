// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEmbedStreamingTextWatermarkResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetCode(v string) *EmbedStreamingTextWatermarkResponseBody
  GetCode() *string 
  SetContent(v string) *EmbedStreamingTextWatermarkResponseBody
  GetContent() *string 
  SetContentCommittedBytes(v int64) *EmbedStreamingTextWatermarkResponseBody
  GetContentCommittedBytes() *int64 
  SetHttpStatusCode(v string) *EmbedStreamingTextWatermarkResponseBody
  GetHttpStatusCode() *string 
  SetMessage(v string) *EmbedStreamingTextWatermarkResponseBody
  GetMessage() *string 
  SetReasoningClosed(v bool) *EmbedStreamingTextWatermarkResponseBody
  GetReasoningClosed() *bool 
  SetReasoningCommittedBytes(v int64) *EmbedStreamingTextWatermarkResponseBody
  GetReasoningCommittedBytes() *int64 
  SetReasoningContent(v string) *EmbedStreamingTextWatermarkResponseBody
  GetReasoningContent() *string 
  SetRequestId(v string) *EmbedStreamingTextWatermarkResponseBody
  GetRequestId() *string 
  SetSuccess(v bool) *EmbedStreamingTextWatermarkResponseBody
  GetSuccess() *bool 
}

type EmbedStreamingTextWatermarkResponseBody struct {
  // The business error code. A value of "OK" is returned if the request is successful.
  // 
  // example:
  // 
  // OK
  Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
  // The cumulative watermarked body text, encoded in Base64. Use this text to completely replace the published text.
  // 
  // example:
  // 
  // ...
  Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
  // The new body text cursor. Pass this value back exactly as received in the next frame.
  // 
  // example:
  // 
  // 1024
  ContentCommittedBytes *int64 `json:"ContentCommittedBytes,omitempty" xml:"ContentCommittedBytes,omitempty"`
  // The HTTP status code. A value of 200 is returned if the request is successful.
  // 
  // example:
  // 
  // 200
  HttpStatusCode *string `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
  // The request-level description or error cause.
  // 
  // example:
  // 
  // success
  Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
  // Indicates whether the reasoning channel is finalized. Pass this value back exactly as received in the next frame.
  // 
  // example:
  // 
  // true
  ReasoningClosed *bool `json:"ReasoningClosed,omitempty" xml:"ReasoningClosed,omitempty"`
  // The new reasoning cursor. Pass this value back exactly as received in the next frame.
  // 
  // example:
  // 
  // 4096
  ReasoningCommittedBytes *int64 `json:"ReasoningCommittedBytes,omitempty" xml:"ReasoningCommittedBytes,omitempty"`
  // The cumulative watermarked reasoning text, encoded in Base64.
  // 
  // example:
  // 
  // ...
  ReasoningContent *string `json:"ReasoningContent,omitempty" xml:"ReasoningContent,omitempty"`
  // The request ID.
  // 
  // example:
  // 
  // A1B2C3D4-E5F6-7890-ABCD-EF1234567890
  RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
  // Indicates whether the request is successful.
  // 
  // example:
  // 
  // true
  Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s EmbedStreamingTextWatermarkResponseBody) String() string {
  return dara.Prettify(s)
}

func (s EmbedStreamingTextWatermarkResponseBody) GoString() string {
  return s.String()
}

func (s *EmbedStreamingTextWatermarkResponseBody) GetCode() *string  {
  return s.Code
}

func (s *EmbedStreamingTextWatermarkResponseBody) GetContent() *string  {
  return s.Content
}

func (s *EmbedStreamingTextWatermarkResponseBody) GetContentCommittedBytes() *int64  {
  return s.ContentCommittedBytes
}

func (s *EmbedStreamingTextWatermarkResponseBody) GetHttpStatusCode() *string  {
  return s.HttpStatusCode
}

func (s *EmbedStreamingTextWatermarkResponseBody) GetMessage() *string  {
  return s.Message
}

func (s *EmbedStreamingTextWatermarkResponseBody) GetReasoningClosed() *bool  {
  return s.ReasoningClosed
}

func (s *EmbedStreamingTextWatermarkResponseBody) GetReasoningCommittedBytes() *int64  {
  return s.ReasoningCommittedBytes
}

func (s *EmbedStreamingTextWatermarkResponseBody) GetReasoningContent() *string  {
  return s.ReasoningContent
}

func (s *EmbedStreamingTextWatermarkResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *EmbedStreamingTextWatermarkResponseBody) GetSuccess() *bool  {
  return s.Success
}

func (s *EmbedStreamingTextWatermarkResponseBody) SetCode(v string) *EmbedStreamingTextWatermarkResponseBody {
  s.Code = &v
  return s
}

func (s *EmbedStreamingTextWatermarkResponseBody) SetContent(v string) *EmbedStreamingTextWatermarkResponseBody {
  s.Content = &v
  return s
}

func (s *EmbedStreamingTextWatermarkResponseBody) SetContentCommittedBytes(v int64) *EmbedStreamingTextWatermarkResponseBody {
  s.ContentCommittedBytes = &v
  return s
}

func (s *EmbedStreamingTextWatermarkResponseBody) SetHttpStatusCode(v string) *EmbedStreamingTextWatermarkResponseBody {
  s.HttpStatusCode = &v
  return s
}

func (s *EmbedStreamingTextWatermarkResponseBody) SetMessage(v string) *EmbedStreamingTextWatermarkResponseBody {
  s.Message = &v
  return s
}

func (s *EmbedStreamingTextWatermarkResponseBody) SetReasoningClosed(v bool) *EmbedStreamingTextWatermarkResponseBody {
  s.ReasoningClosed = &v
  return s
}

func (s *EmbedStreamingTextWatermarkResponseBody) SetReasoningCommittedBytes(v int64) *EmbedStreamingTextWatermarkResponseBody {
  s.ReasoningCommittedBytes = &v
  return s
}

func (s *EmbedStreamingTextWatermarkResponseBody) SetReasoningContent(v string) *EmbedStreamingTextWatermarkResponseBody {
  s.ReasoningContent = &v
  return s
}

func (s *EmbedStreamingTextWatermarkResponseBody) SetRequestId(v string) *EmbedStreamingTextWatermarkResponseBody {
  s.RequestId = &v
  return s
}

func (s *EmbedStreamingTextWatermarkResponseBody) SetSuccess(v bool) *EmbedStreamingTextWatermarkResponseBody {
  s.Success = &v
  return s
}

func (s *EmbedStreamingTextWatermarkResponseBody) Validate() error {
  return dara.Validate(s)
}


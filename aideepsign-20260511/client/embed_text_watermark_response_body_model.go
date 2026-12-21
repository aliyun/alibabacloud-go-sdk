// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEmbedTextWatermarkResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetCode(v string) *EmbedTextWatermarkResponseBody
  GetCode() *string 
  SetCommittedBytes(v int64) *EmbedTextWatermarkResponseBody
  GetCommittedBytes() *int64 
  SetContent(v string) *EmbedTextWatermarkResponseBody
  GetContent() *string 
  SetHttpStatusCode(v string) *EmbedTextWatermarkResponseBody
  GetHttpStatusCode() *string 
  SetMessage(v string) *EmbedTextWatermarkResponseBody
  GetMessage() *string 
  SetRequestId(v string) *EmbedTextWatermarkResponseBody
  GetRequestId() *string 
  SetSuccess(v bool) *EmbedTextWatermarkResponseBody
  GetSuccess() *bool 
  SetWatermarked(v bool) *EmbedTextWatermarkResponseBody
  GetWatermarked() *bool 
}

type EmbedTextWatermarkResponseBody struct {
  // The business error code. "OK" is returned if the request is successful.
  // 
  // example:
  // 
  // OK
  Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
  // The number of input bytes confirmed as committed by the algorithm.
  // 
  // example:
  // 
  // 2048
  CommittedBytes *int64 `json:"CommittedBytes,omitempty" xml:"CommittedBytes,omitempty"`
  // The text with the embedded watermark, encoded in Base64 UTF-8. This can be directly passed as the Text parameter to ExtractTextWatermark. You must decode it before publishing.
  // 
  // example:
  // 
  // 5paH5q2j...
  Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
  // The HTTP status code. A value of 200 is returned if the request is successful.
  // 
  // example:
  // 
  // 200
  HttpStatusCode *string `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
  // The request-level description or error cause. For extraction operations, this provides the determination description upon success.
  // 
  // example:
  // 
  // success
  Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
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
  // Indicates whether the watermark was actually embedded. A value of false indicates that the text was returned as-is because it was too short to provide sufficient embedding positions. This is not a failure.
  // 
  // example:
  // 
  // true
  Watermarked *bool `json:"Watermarked,omitempty" xml:"Watermarked,omitempty"`
}

func (s EmbedTextWatermarkResponseBody) String() string {
  return dara.Prettify(s)
}

func (s EmbedTextWatermarkResponseBody) GoString() string {
  return s.String()
}

func (s *EmbedTextWatermarkResponseBody) GetCode() *string  {
  return s.Code
}

func (s *EmbedTextWatermarkResponseBody) GetCommittedBytes() *int64  {
  return s.CommittedBytes
}

func (s *EmbedTextWatermarkResponseBody) GetContent() *string  {
  return s.Content
}

func (s *EmbedTextWatermarkResponseBody) GetHttpStatusCode() *string  {
  return s.HttpStatusCode
}

func (s *EmbedTextWatermarkResponseBody) GetMessage() *string  {
  return s.Message
}

func (s *EmbedTextWatermarkResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *EmbedTextWatermarkResponseBody) GetSuccess() *bool  {
  return s.Success
}

func (s *EmbedTextWatermarkResponseBody) GetWatermarked() *bool  {
  return s.Watermarked
}

func (s *EmbedTextWatermarkResponseBody) SetCode(v string) *EmbedTextWatermarkResponseBody {
  s.Code = &v
  return s
}

func (s *EmbedTextWatermarkResponseBody) SetCommittedBytes(v int64) *EmbedTextWatermarkResponseBody {
  s.CommittedBytes = &v
  return s
}

func (s *EmbedTextWatermarkResponseBody) SetContent(v string) *EmbedTextWatermarkResponseBody {
  s.Content = &v
  return s
}

func (s *EmbedTextWatermarkResponseBody) SetHttpStatusCode(v string) *EmbedTextWatermarkResponseBody {
  s.HttpStatusCode = &v
  return s
}

func (s *EmbedTextWatermarkResponseBody) SetMessage(v string) *EmbedTextWatermarkResponseBody {
  s.Message = &v
  return s
}

func (s *EmbedTextWatermarkResponseBody) SetRequestId(v string) *EmbedTextWatermarkResponseBody {
  s.RequestId = &v
  return s
}

func (s *EmbedTextWatermarkResponseBody) SetSuccess(v bool) *EmbedTextWatermarkResponseBody {
  s.Success = &v
  return s
}

func (s *EmbedTextWatermarkResponseBody) SetWatermarked(v bool) *EmbedTextWatermarkResponseBody {
  s.Watermarked = &v
  return s
}

func (s *EmbedTextWatermarkResponseBody) Validate() error {
  return dara.Validate(s)
}


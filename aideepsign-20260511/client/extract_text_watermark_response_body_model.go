// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExtractTextWatermarkResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetCode(v string) *ExtractTextWatermarkResponseBody
  GetCode() *string 
  SetDecisionCode(v int32) *ExtractTextWatermarkResponseBody
  GetDecisionCode() *int32 
  SetDetected(v bool) *ExtractTextWatermarkResponseBody
  GetDetected() *bool 
  SetExtractionVersion(v string) *ExtractTextWatermarkResponseBody
  GetExtractionVersion() *string 
  SetHttpStatusCode(v string) *ExtractTextWatermarkResponseBody
  GetHttpStatusCode() *string 
  SetMessage(v string) *ExtractTextWatermarkResponseBody
  GetMessage() *string 
  SetPossibleWatermarkProbability(v float64) *ExtractTextWatermarkResponseBody
  GetPossibleWatermarkProbability() *float64 
  SetRequestId(v string) *ExtractTextWatermarkResponseBody
  GetRequestId() *string 
  SetScope(v string) *ExtractTextWatermarkResponseBody
  GetScope() *string 
  SetSuccess(v bool) *ExtractTextWatermarkResponseBody
  GetSuccess() *bool 
  SetWarnings(v []*string) *ExtractTextWatermarkResponseBody
  GetWarnings() []*string 
}

type ExtractTextWatermarkResponseBody struct {
  // Indicates whether the request is successful. The value OK is returned if the request is successful.
  // 
  // example:
  // 
  // OK
  Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
  // The decision code. A value of 100 indicates that a watermark with the specified key is detected. A value of 10 indicates insufficient evidence to draw a conclusion.
  // 
  // example:
  // 
  // 100
  DecisionCode *int32 `json:"DecisionCode,omitempty" xml:"DecisionCode,omitempty"`
  // Indicates whether a watermark is detected.
  // 
  // example:
  // 
  // true
  Detected *bool `json:"Detected,omitempty" xml:"Detected,omitempty"`
  // The extraction algorithm version.
  // 
  // example:
  // 
  // 0.12.0
  ExtractionVersion *string `json:"ExtractionVersion,omitempty" xml:"ExtractionVersion,omitempty"`
  // The HTTP status code. A value of 200 is returned if the request is successful.
  // 
  // example:
  // 
  // 200
  HttpStatusCode *string `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
  // The request-level description or error cause. For extraction operations, this is the decision description when the request is successful.
  // 
  // example:
  // 
  // success
  Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
  // The probability of a possible watermark. This parameter is returned only when the decision code is 10.
  // 
  // example:
  // 
  // 0.42
  PossibleWatermarkProbability *float64 `json:"PossibleWatermarkProbability,omitempty" xml:"PossibleWatermarkProbability,omitempty"`
  // The request ID.
  // 
  // example:
  // 
  // A1B2C3D4-E5F6-7890-ABCD-EF1234567890
  RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
  // The decision scope.
  // 
  // example:
  // 
  // whole
  Scope *string `json:"Scope,omitempty" xml:"Scope,omitempty"`
  // Indicates whether the request is successful.
  // 
  // example:
  // 
  // true
  Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
  // The algorithm warnings.
  // 
  // example:
  // 
  // ["Some content is inconsistent with the watermark and may have been modified."]
  Warnings []*string `json:"Warnings,omitempty" xml:"Warnings,omitempty" type:"Repeated"`
}

func (s ExtractTextWatermarkResponseBody) String() string {
  return dara.Prettify(s)
}

func (s ExtractTextWatermarkResponseBody) GoString() string {
  return s.String()
}

func (s *ExtractTextWatermarkResponseBody) GetCode() *string  {
  return s.Code
}

func (s *ExtractTextWatermarkResponseBody) GetDecisionCode() *int32  {
  return s.DecisionCode
}

func (s *ExtractTextWatermarkResponseBody) GetDetected() *bool  {
  return s.Detected
}

func (s *ExtractTextWatermarkResponseBody) GetExtractionVersion() *string  {
  return s.ExtractionVersion
}

func (s *ExtractTextWatermarkResponseBody) GetHttpStatusCode() *string  {
  return s.HttpStatusCode
}

func (s *ExtractTextWatermarkResponseBody) GetMessage() *string  {
  return s.Message
}

func (s *ExtractTextWatermarkResponseBody) GetPossibleWatermarkProbability() *float64  {
  return s.PossibleWatermarkProbability
}

func (s *ExtractTextWatermarkResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *ExtractTextWatermarkResponseBody) GetScope() *string  {
  return s.Scope
}

func (s *ExtractTextWatermarkResponseBody) GetSuccess() *bool  {
  return s.Success
}

func (s *ExtractTextWatermarkResponseBody) GetWarnings() []*string  {
  return s.Warnings
}

func (s *ExtractTextWatermarkResponseBody) SetCode(v string) *ExtractTextWatermarkResponseBody {
  s.Code = &v
  return s
}

func (s *ExtractTextWatermarkResponseBody) SetDecisionCode(v int32) *ExtractTextWatermarkResponseBody {
  s.DecisionCode = &v
  return s
}

func (s *ExtractTextWatermarkResponseBody) SetDetected(v bool) *ExtractTextWatermarkResponseBody {
  s.Detected = &v
  return s
}

func (s *ExtractTextWatermarkResponseBody) SetExtractionVersion(v string) *ExtractTextWatermarkResponseBody {
  s.ExtractionVersion = &v
  return s
}

func (s *ExtractTextWatermarkResponseBody) SetHttpStatusCode(v string) *ExtractTextWatermarkResponseBody {
  s.HttpStatusCode = &v
  return s
}

func (s *ExtractTextWatermarkResponseBody) SetMessage(v string) *ExtractTextWatermarkResponseBody {
  s.Message = &v
  return s
}

func (s *ExtractTextWatermarkResponseBody) SetPossibleWatermarkProbability(v float64) *ExtractTextWatermarkResponseBody {
  s.PossibleWatermarkProbability = &v
  return s
}

func (s *ExtractTextWatermarkResponseBody) SetRequestId(v string) *ExtractTextWatermarkResponseBody {
  s.RequestId = &v
  return s
}

func (s *ExtractTextWatermarkResponseBody) SetScope(v string) *ExtractTextWatermarkResponseBody {
  s.Scope = &v
  return s
}

func (s *ExtractTextWatermarkResponseBody) SetSuccess(v bool) *ExtractTextWatermarkResponseBody {
  s.Success = &v
  return s
}

func (s *ExtractTextWatermarkResponseBody) SetWarnings(v []*string) *ExtractTextWatermarkResponseBody {
  s.Warnings = v
  return s
}

func (s *ExtractTextWatermarkResponseBody) Validate() error {
  return dara.Validate(s)
}


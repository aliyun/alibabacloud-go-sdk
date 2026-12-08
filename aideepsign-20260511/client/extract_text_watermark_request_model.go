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
  SetIncludePoints(v bool) *ExtractTextWatermarkRequest
  GetIncludePoints() *bool 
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
  // Specifies whether to return the hit point details in PointsDetailJson.
  // 
  // example:
  // 
  // false
  IncludePoints *bool `json:"IncludePoints,omitempty" xml:"IncludePoints,omitempty"`
  // The Base64-encoded UTF-8 text to be detected. The size limit is 260 KiB based on the decoded raw UTF-8 byte count.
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

func (s *ExtractTextWatermarkRequest) GetIncludePoints() *bool  {
  return s.IncludePoints
}

func (s *ExtractTextWatermarkRequest) GetText() *string  {
  return s.Text
}

func (s *ExtractTextWatermarkRequest) SetFromStart(v bool) *ExtractTextWatermarkRequest {
  s.FromStart = &v
  return s
}

func (s *ExtractTextWatermarkRequest) SetIncludePoints(v bool) *ExtractTextWatermarkRequest {
  s.IncludePoints = &v
  return s
}

func (s *ExtractTextWatermarkRequest) SetText(v string) *ExtractTextWatermarkRequest {
  s.Text = &v
  return s
}

func (s *ExtractTextWatermarkRequest) Validate() error {
  return dara.Validate(s)
}


// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAiTryOnResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *AiTryOnResponseBody
	GetCode() *string
	SetData(v *AiTryOnResponseBodyData) *AiTryOnResponseBody
	GetData() *AiTryOnResponseBodyData
	SetMessage(v string) *AiTryOnResponseBody
	GetMessage() *string
	SetRequestId(v string) *AiTryOnResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *AiTryOnResponseBody
	GetSuccess() *bool
}

type AiTryOnResponseBody struct {
	// The error code. This parameter is not returned if the call is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned result struct.
	//
	// example:
	//
	// "Data": {
	//
	//     "ImageUrl": "https://dashscope-a717.oss-accelerate.aliyuncs.com/1d/7a/20261109/2f0f/06ca433e-c997-9332-bfe1-2153b49dbca6_qwen_image3_serving_output_0.png?Expires=17942978&OSSAccessKeyId=LTAI5tPxpi****jmWrFXrym1&Signature=J2iuXQNt5dA0PR***%2FSTJyo3fEK58%3D",
	//
	//     "UsageMap": {
	//
	//       "ProcessedImageCount": 1,
	//
	//       "Resolution": "1K"
	//
	//     },
	//
	//     "ImageHeight": "1536",
	//
	//     "ImageWidth": "1024"
	//
	//   },
	Data *AiTryOnResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The status message. If the call is successful, success is returned. If the call fails, the error message is returned.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID, which is used to identify a unique request.
	//
	// example:
	//
	// E1AD60F1-BAC7-546B-9533-E7AD02B16E3F
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful. A value of true indicates success, and a value of false indicates failure.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s AiTryOnResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AiTryOnResponseBody) GoString() string {
	return s.String()
}

func (s *AiTryOnResponseBody) GetCode() *string {
	return s.Code
}

func (s *AiTryOnResponseBody) GetData() *AiTryOnResponseBodyData {
	return s.Data
}

func (s *AiTryOnResponseBody) GetMessage() *string {
	return s.Message
}

func (s *AiTryOnResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AiTryOnResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *AiTryOnResponseBody) SetCode(v string) *AiTryOnResponseBody {
	s.Code = &v
	return s
}

func (s *AiTryOnResponseBody) SetData(v *AiTryOnResponseBodyData) *AiTryOnResponseBody {
	s.Data = v
	return s
}

func (s *AiTryOnResponseBody) SetMessage(v string) *AiTryOnResponseBody {
	s.Message = &v
	return s
}

func (s *AiTryOnResponseBody) SetRequestId(v string) *AiTryOnResponseBody {
	s.RequestId = &v
	return s
}

func (s *AiTryOnResponseBody) SetSuccess(v bool) *AiTryOnResponseBody {
	s.Success = &v
	return s
}

func (s *AiTryOnResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AiTryOnResponseBodyData struct {
	// The actual height of the generated image in pixels.
	//
	// example:
	//
	// 1360
	ImageHeight *string `json:"ImageHeight,omitempty" xml:"ImageHeight,omitempty"`
	// The URL of the generated result image.
	//
	// example:
	//
	// https://example.com/virtual-try-on-result.png
	ImageUrl *string `json:"ImageUrl,omitempty" xml:"ImageUrl,omitempty"`
	// The actual width of the generated image in pixels.
	//
	// example:
	//
	// 768
	ImageWidth *string `json:"ImageWidth,omitempty" xml:"ImageWidth,omitempty"`
	// The usage field.
	//
	// example:
	//
	// {"ProcessedImageCount":1,"Resolution":"1K"}
	UsageMap *AiTryOnResponseBodyDataUsageMap `json:"UsageMap,omitempty" xml:"UsageMap,omitempty" type:"Struct"`
}

func (s AiTryOnResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s AiTryOnResponseBodyData) GoString() string {
	return s.String()
}

func (s *AiTryOnResponseBodyData) GetImageHeight() *string {
	return s.ImageHeight
}

func (s *AiTryOnResponseBodyData) GetImageUrl() *string {
	return s.ImageUrl
}

func (s *AiTryOnResponseBodyData) GetImageWidth() *string {
	return s.ImageWidth
}

func (s *AiTryOnResponseBodyData) GetUsageMap() *AiTryOnResponseBodyDataUsageMap {
	return s.UsageMap
}

func (s *AiTryOnResponseBodyData) SetImageHeight(v string) *AiTryOnResponseBodyData {
	s.ImageHeight = &v
	return s
}

func (s *AiTryOnResponseBodyData) SetImageUrl(v string) *AiTryOnResponseBodyData {
	s.ImageUrl = &v
	return s
}

func (s *AiTryOnResponseBodyData) SetImageWidth(v string) *AiTryOnResponseBodyData {
	s.ImageWidth = &v
	return s
}

func (s *AiTryOnResponseBodyData) SetUsageMap(v *AiTryOnResponseBodyDataUsageMap) *AiTryOnResponseBodyData {
	s.UsageMap = v
	return s
}

func (s *AiTryOnResponseBodyData) Validate() error {
	if s.UsageMap != nil {
		if err := s.UsageMap.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AiTryOnResponseBodyDataUsageMap struct {
	// The number of processed images.
	//
	// example:
	//
	// 1
	ProcessedImageCount *int64 `json:"ProcessedImageCount,omitempty" xml:"ProcessedImageCount,omitempty"`
	// The resolution of the processed image.
	//
	// example:
	//
	// 1K
	Resolution *string `json:"Resolution,omitempty" xml:"Resolution,omitempty"`
}

func (s AiTryOnResponseBodyDataUsageMap) String() string {
	return dara.Prettify(s)
}

func (s AiTryOnResponseBodyDataUsageMap) GoString() string {
	return s.String()
}

func (s *AiTryOnResponseBodyDataUsageMap) GetProcessedImageCount() *int64 {
	return s.ProcessedImageCount
}

func (s *AiTryOnResponseBodyDataUsageMap) GetResolution() *string {
	return s.Resolution
}

func (s *AiTryOnResponseBodyDataUsageMap) SetProcessedImageCount(v int64) *AiTryOnResponseBodyDataUsageMap {
	s.ProcessedImageCount = &v
	return s
}

func (s *AiTryOnResponseBodyDataUsageMap) SetResolution(v string) *AiTryOnResponseBodyDataUsageMap {
	s.Resolution = &v
	return s
}

func (s *AiTryOnResponseBodyDataUsageMap) Validate() error {
	return dara.Validate(s)
}

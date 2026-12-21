// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFaceQualityCheckResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *FaceQualityCheckResponseBody
	GetCode() *string
	SetMessage(v string) *FaceQualityCheckResponseBody
	GetMessage() *string
	SetRequestId(v string) *FaceQualityCheckResponseBody
	GetRequestId() *string
	SetResult(v *FaceQualityCheckResponseBodyResult) *FaceQualityCheckResponseBody
	GetResult() *FaceQualityCheckResponseBodyResult
}

type FaceQualityCheckResponseBody struct {
	// The return code.
	//
	// example:
	//
	// Success
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned message.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 01A1E753-4906-5161-B1E5-80EB688D5920
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The returned result.
	//
	// example:
	//
	// {
	//
	//     "Passed": "Y",
	//
	//     "ExtFaceInfo": {
	//
	//       "FaceQualityScore": 74.39,
	//
	//       "SharpnessScore": 79.59,
	//
	//       "KaOcclusionScore": 100,
	//
	//       "OcclusionScore": 99.99,
	//
	//       "IlluminationScore": 79.3
	//
	//     },
	//
	//     "SubCode": "200",
	//
	//     "TransactionId": "shsf35a86887d3c3e9**********"
	//
	//   }
	Result *FaceQualityCheckResponseBodyResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Struct"`
}

func (s FaceQualityCheckResponseBody) String() string {
	return dara.Prettify(s)
}

func (s FaceQualityCheckResponseBody) GoString() string {
	return s.String()
}

func (s *FaceQualityCheckResponseBody) GetCode() *string {
	return s.Code
}

func (s *FaceQualityCheckResponseBody) GetMessage() *string {
	return s.Message
}

func (s *FaceQualityCheckResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *FaceQualityCheckResponseBody) GetResult() *FaceQualityCheckResponseBodyResult {
	return s.Result
}

func (s *FaceQualityCheckResponseBody) SetCode(v string) *FaceQualityCheckResponseBody {
	s.Code = &v
	return s
}

func (s *FaceQualityCheckResponseBody) SetMessage(v string) *FaceQualityCheckResponseBody {
	s.Message = &v
	return s
}

func (s *FaceQualityCheckResponseBody) SetRequestId(v string) *FaceQualityCheckResponseBody {
	s.RequestId = &v
	return s
}

func (s *FaceQualityCheckResponseBody) SetResult(v *FaceQualityCheckResponseBodyResult) *FaceQualityCheckResponseBody {
	s.Result = v
	return s
}

func (s *FaceQualityCheckResponseBody) Validate() error {
	if s.Result != nil {
		if err := s.Result.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type FaceQualityCheckResponseBodyResult struct {
	// The related result information.
	//
	// example:
	//
	// {
	//
	//   "FaceQualityScore": 76.69,
	//
	//   "SharpnessScore": 60.78,
	//
	//   "KaOcclusionScore": 100,
	//
	//   "OcclusionScore": 99.99,
	//
	//   "IlluminationScore": 97.43
	//
	// }
	ExtFaceInfo *FaceQualityCheckResponseBodyResultExtFaceInfo `json:"ExtFaceInfo,omitempty" xml:"ExtFaceInfo,omitempty" type:"Struct"`
	// Indicates whether the authentication is passed. Valid values:
	//
	// - Y: Passed.
	//
	// - N: Failed.
	//
	// example:
	//
	// Y
	Passed *string `json:"Passed,omitempty" xml:"Passed,omitempty"`
	// The description of the authentication result.
	//
	// example:
	//
	// 200
	SubCode *string `json:"SubCode,omitempty" xml:"SubCode,omitempty"`
	// The unique identifier of the authentication request.
	//
	// example:
	//
	// shsf35a86887d3c3e937a2fed304764e
	TransactionId *string `json:"TransactionId,omitempty" xml:"TransactionId,omitempty"`
}

func (s FaceQualityCheckResponseBodyResult) String() string {
	return dara.Prettify(s)
}

func (s FaceQualityCheckResponseBodyResult) GoString() string {
	return s.String()
}

func (s *FaceQualityCheckResponseBodyResult) GetExtFaceInfo() *FaceQualityCheckResponseBodyResultExtFaceInfo {
	return s.ExtFaceInfo
}

func (s *FaceQualityCheckResponseBodyResult) GetPassed() *string {
	return s.Passed
}

func (s *FaceQualityCheckResponseBodyResult) GetSubCode() *string {
	return s.SubCode
}

func (s *FaceQualityCheckResponseBodyResult) GetTransactionId() *string {
	return s.TransactionId
}

func (s *FaceQualityCheckResponseBodyResult) SetExtFaceInfo(v *FaceQualityCheckResponseBodyResultExtFaceInfo) *FaceQualityCheckResponseBodyResult {
	s.ExtFaceInfo = v
	return s
}

func (s *FaceQualityCheckResponseBodyResult) SetPassed(v string) *FaceQualityCheckResponseBodyResult {
	s.Passed = &v
	return s
}

func (s *FaceQualityCheckResponseBodyResult) SetSubCode(v string) *FaceQualityCheckResponseBodyResult {
	s.SubCode = &v
	return s
}

func (s *FaceQualityCheckResponseBodyResult) SetTransactionId(v string) *FaceQualityCheckResponseBodyResult {
	s.TransactionId = &v
	return s
}

func (s *FaceQualityCheckResponseBodyResult) Validate() error {
	if s.ExtFaceInfo != nil {
		if err := s.ExtFaceInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type FaceQualityCheckResponseBodyResultExtFaceInfo struct {
	// The overall quality score.
	//
	// example:
	//
	// 39.04
	FaceQualityScore *float64 `json:"FaceQualityScore,omitempty" xml:"FaceQualityScore,omitempty"`
	// The illumination score.
	//
	// example:
	//
	// 0.02
	IlluminationScore *float64 `json:"IlluminationScore,omitempty" xml:"IlluminationScore,omitempty"`
	// The key area occlusion score.
	//
	// example:
	//
	// 20
	KaOcclusionScore *float64 `json:"KaOcclusionScore,omitempty" xml:"KaOcclusionScore,omitempty"`
	// The occlusion score.
	//
	// example:
	//
	// 50.26
	OcclusionScore *float64 `json:"OcclusionScore,omitempty" xml:"OcclusionScore,omitempty"`
	// The sharpness score.
	//
	// example:
	//
	// 86.47
	SharpnessScore *float64 `json:"SharpnessScore,omitempty" xml:"SharpnessScore,omitempty"`
}

func (s FaceQualityCheckResponseBodyResultExtFaceInfo) String() string {
	return dara.Prettify(s)
}

func (s FaceQualityCheckResponseBodyResultExtFaceInfo) GoString() string {
	return s.String()
}

func (s *FaceQualityCheckResponseBodyResultExtFaceInfo) GetFaceQualityScore() *float64 {
	return s.FaceQualityScore
}

func (s *FaceQualityCheckResponseBodyResultExtFaceInfo) GetIlluminationScore() *float64 {
	return s.IlluminationScore
}

func (s *FaceQualityCheckResponseBodyResultExtFaceInfo) GetKaOcclusionScore() *float64 {
	return s.KaOcclusionScore
}

func (s *FaceQualityCheckResponseBodyResultExtFaceInfo) GetOcclusionScore() *float64 {
	return s.OcclusionScore
}

func (s *FaceQualityCheckResponseBodyResultExtFaceInfo) GetSharpnessScore() *float64 {
	return s.SharpnessScore
}

func (s *FaceQualityCheckResponseBodyResultExtFaceInfo) SetFaceQualityScore(v float64) *FaceQualityCheckResponseBodyResultExtFaceInfo {
	s.FaceQualityScore = &v
	return s
}

func (s *FaceQualityCheckResponseBodyResultExtFaceInfo) SetIlluminationScore(v float64) *FaceQualityCheckResponseBodyResultExtFaceInfo {
	s.IlluminationScore = &v
	return s
}

func (s *FaceQualityCheckResponseBodyResultExtFaceInfo) SetKaOcclusionScore(v float64) *FaceQualityCheckResponseBodyResultExtFaceInfo {
	s.KaOcclusionScore = &v
	return s
}

func (s *FaceQualityCheckResponseBodyResultExtFaceInfo) SetOcclusionScore(v float64) *FaceQualityCheckResponseBodyResultExtFaceInfo {
	s.OcclusionScore = &v
	return s
}

func (s *FaceQualityCheckResponseBodyResultExtFaceInfo) SetSharpnessScore(v float64) *FaceQualityCheckResponseBodyResultExtFaceInfo {
	s.SharpnessScore = &v
	return s
}

func (s *FaceQualityCheckResponseBodyResultExtFaceInfo) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFaceSearchResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *FaceSearchResponseBody
	GetCode() *string
	SetMessage(v string) *FaceSearchResponseBody
	GetMessage() *string
	SetRequestId(v string) *FaceSearchResponseBody
	GetRequestId() *string
	SetResult(v *FaceSearchResponseBodyResult) *FaceSearchResponseBody
	GetResult() *FaceSearchResponseBodyResult
}

type FaceSearchResponseBody struct {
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
	// 01A2106E-8705-599A-8435-E2F11C18D96C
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
	//     "TransactionId": "hksb7ba1b28130d24e015d694361****"
	//
	//   }
	Result *FaceSearchResponseBodyResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Struct"`
}

func (s FaceSearchResponseBody) String() string {
	return dara.Prettify(s)
}

func (s FaceSearchResponseBody) GoString() string {
	return s.String()
}

func (s *FaceSearchResponseBody) GetCode() *string {
	return s.Code
}

func (s *FaceSearchResponseBody) GetMessage() *string {
	return s.Message
}

func (s *FaceSearchResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *FaceSearchResponseBody) GetResult() *FaceSearchResponseBodyResult {
	return s.Result
}

func (s *FaceSearchResponseBody) SetCode(v string) *FaceSearchResponseBody {
	s.Code = &v
	return s
}

func (s *FaceSearchResponseBody) SetMessage(v string) *FaceSearchResponseBody {
	s.Message = &v
	return s
}

func (s *FaceSearchResponseBody) SetRequestId(v string) *FaceSearchResponseBody {
	s.RequestId = &v
	return s
}

func (s *FaceSearchResponseBody) SetResult(v *FaceSearchResponseBodyResult) *FaceSearchResponseBody {
	s.Result = v
	return s
}

func (s *FaceSearchResponseBody) Validate() error {
	if s.Result != nil {
		if err := s.Result.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type FaceSearchResponseBodyResult struct {
	// The duplicate face search result. This parameter is returned when a similar face is retrieved.
	//
	// The returned fields are defined as follows:
	//
	// - faceGroupCode: the code of the face library to which the similar face belongs.
	//
	// - faceId: the ID of the similar face.
	//
	// - merchantUserId: the unique user ID of the similar face.
	//
	// - score: the similarity score of the similar face.
	//
	// example:
	//
	// [
	//
	//     {
	//
	//         "faceGroupCode": "sg7****uzt",
	//
	//         "faceId": "f5a921*******9e792ec84c8f0ca592a",
	//
	//         "merchantUserId": "fa****01"
	//
	//     }
	//
	// ]
	DuplicateFace *string `json:"DuplicateFace,omitempty" xml:"DuplicateFace,omitempty"`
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
	ExtFaceInfo *FaceSearchResponseBodyResultExtFaceInfo `json:"ExtFaceInfo,omitempty" xml:"ExtFaceInfo,omitempty" type:"Struct"`
	// Indicates whether the authentication is passed.
	//
	// - Y: passed.
	//
	// - N: not passed.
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
	// hksb7ba1b28130d24e015d694361****
	TransactionId *string `json:"TransactionId,omitempty" xml:"TransactionId,omitempty"`
}

func (s FaceSearchResponseBodyResult) String() string {
	return dara.Prettify(s)
}

func (s FaceSearchResponseBodyResult) GoString() string {
	return s.String()
}

func (s *FaceSearchResponseBodyResult) GetDuplicateFace() *string {
	return s.DuplicateFace
}

func (s *FaceSearchResponseBodyResult) GetExtFaceInfo() *FaceSearchResponseBodyResultExtFaceInfo {
	return s.ExtFaceInfo
}

func (s *FaceSearchResponseBodyResult) GetPassed() *string {
	return s.Passed
}

func (s *FaceSearchResponseBodyResult) GetSubCode() *string {
	return s.SubCode
}

func (s *FaceSearchResponseBodyResult) GetTransactionId() *string {
	return s.TransactionId
}

func (s *FaceSearchResponseBodyResult) SetDuplicateFace(v string) *FaceSearchResponseBodyResult {
	s.DuplicateFace = &v
	return s
}

func (s *FaceSearchResponseBodyResult) SetExtFaceInfo(v *FaceSearchResponseBodyResultExtFaceInfo) *FaceSearchResponseBodyResult {
	s.ExtFaceInfo = v
	return s
}

func (s *FaceSearchResponseBodyResult) SetPassed(v string) *FaceSearchResponseBodyResult {
	s.Passed = &v
	return s
}

func (s *FaceSearchResponseBodyResult) SetSubCode(v string) *FaceSearchResponseBodyResult {
	s.SubCode = &v
	return s
}

func (s *FaceSearchResponseBodyResult) SetTransactionId(v string) *FaceSearchResponseBodyResult {
	s.TransactionId = &v
	return s
}

func (s *FaceSearchResponseBodyResult) Validate() error {
	if s.ExtFaceInfo != nil {
		if err := s.ExtFaceInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type FaceSearchResponseBodyResultExtFaceInfo struct {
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

func (s FaceSearchResponseBodyResultExtFaceInfo) String() string {
	return dara.Prettify(s)
}

func (s FaceSearchResponseBodyResultExtFaceInfo) GoString() string {
	return s.String()
}

func (s *FaceSearchResponseBodyResultExtFaceInfo) GetFaceQualityScore() *float64 {
	return s.FaceQualityScore
}

func (s *FaceSearchResponseBodyResultExtFaceInfo) GetIlluminationScore() *float64 {
	return s.IlluminationScore
}

func (s *FaceSearchResponseBodyResultExtFaceInfo) GetKaOcclusionScore() *float64 {
	return s.KaOcclusionScore
}

func (s *FaceSearchResponseBodyResultExtFaceInfo) GetOcclusionScore() *float64 {
	return s.OcclusionScore
}

func (s *FaceSearchResponseBodyResultExtFaceInfo) GetSharpnessScore() *float64 {
	return s.SharpnessScore
}

func (s *FaceSearchResponseBodyResultExtFaceInfo) SetFaceQualityScore(v float64) *FaceSearchResponseBodyResultExtFaceInfo {
	s.FaceQualityScore = &v
	return s
}

func (s *FaceSearchResponseBodyResultExtFaceInfo) SetIlluminationScore(v float64) *FaceSearchResponseBodyResultExtFaceInfo {
	s.IlluminationScore = &v
	return s
}

func (s *FaceSearchResponseBodyResultExtFaceInfo) SetKaOcclusionScore(v float64) *FaceSearchResponseBodyResultExtFaceInfo {
	s.KaOcclusionScore = &v
	return s
}

func (s *FaceSearchResponseBodyResultExtFaceInfo) SetOcclusionScore(v float64) *FaceSearchResponseBodyResultExtFaceInfo {
	s.OcclusionScore = &v
	return s
}

func (s *FaceSearchResponseBodyResultExtFaceInfo) SetSharpnessScore(v float64) *FaceSearchResponseBodyResultExtFaceInfo {
	s.SharpnessScore = &v
	return s
}

func (s *FaceSearchResponseBodyResultExtFaceInfo) Validate() error {
	return dara.Validate(s)
}

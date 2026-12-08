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
	Code      *string                       `json:"Code,omitempty" xml:"Code,omitempty"`
	Message   *string                       `json:"Message,omitempty" xml:"Message,omitempty"`
	RequestId *string                       `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Result    *FaceSearchResponseBodyResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Struct"`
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
	DuplicateFace *string                                  `json:"DuplicateFace,omitempty" xml:"DuplicateFace,omitempty"`
	ExtFaceInfo   *FaceSearchResponseBodyResultExtFaceInfo `json:"ExtFaceInfo,omitempty" xml:"ExtFaceInfo,omitempty" type:"Struct"`
	Passed        *string                                  `json:"Passed,omitempty" xml:"Passed,omitempty"`
	SubCode       *string                                  `json:"SubCode,omitempty" xml:"SubCode,omitempty"`
	TransactionId *string                                  `json:"TransactionId,omitempty" xml:"TransactionId,omitempty"`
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
	// example:
	//
	// 39.04
	FaceQualityScore *float64 `json:"FaceQualityScore,omitempty" xml:"FaceQualityScore,omitempty"`
	// example:
	//
	// 0.02
	IlluminationScore *float64 `json:"IlluminationScore,omitempty" xml:"IlluminationScore,omitempty"`
	// example:
	//
	// 20
	KaOcclusionScore *float64 `json:"KaOcclusionScore,omitempty" xml:"KaOcclusionScore,omitempty"`
	// example:
	//
	// 50.26
	OcclusionScore *float64 `json:"OcclusionScore,omitempty" xml:"OcclusionScore,omitempty"`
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

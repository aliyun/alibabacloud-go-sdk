// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeepfakeDetectIntlResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeepfakeDetectIntlResponseBody
	GetCode() *string
	SetMessage(v string) *DeepfakeDetectIntlResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeepfakeDetectIntlResponseBody
	GetRequestId() *string
	SetResultObject(v *DeepfakeDetectIntlResponseBodyResultObject) *DeepfakeDetectIntlResponseBody
	GetResultObject() *DeepfakeDetectIntlResponseBodyResultObject
}

type DeepfakeDetectIntlResponseBody struct {
	// The return code. A value of 200 indicates that the request is successful. Other values indicate that the request failed.
	//
	// example:
	//
	// 200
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
	// 8FC3D6AC-9FED-4311-8DA7-C4BF47D9F260
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The returned result.
	ResultObject *DeepfakeDetectIntlResponseBodyResultObject `json:"ResultObject,omitempty" xml:"ResultObject,omitempty" type:"Struct"`
}

func (s DeepfakeDetectIntlResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeepfakeDetectIntlResponseBody) GoString() string {
	return s.String()
}

func (s *DeepfakeDetectIntlResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeepfakeDetectIntlResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeepfakeDetectIntlResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeepfakeDetectIntlResponseBody) GetResultObject() *DeepfakeDetectIntlResponseBodyResultObject {
	return s.ResultObject
}

func (s *DeepfakeDetectIntlResponseBody) SetCode(v string) *DeepfakeDetectIntlResponseBody {
	s.Code = &v
	return s
}

func (s *DeepfakeDetectIntlResponseBody) SetMessage(v string) *DeepfakeDetectIntlResponseBody {
	s.Message = &v
	return s
}

func (s *DeepfakeDetectIntlResponseBody) SetRequestId(v string) *DeepfakeDetectIntlResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeepfakeDetectIntlResponseBody) SetResultObject(v *DeepfakeDetectIntlResponseBodyResultObject) *DeepfakeDetectIntlResponseBody {
	s.ResultObject = v
	return s
}

func (s *DeepfakeDetectIntlResponseBody) Validate() error {
	if s.ResultObject != nil {
		if err := s.ResultObject.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeepfakeDetectIntlResponseBodyResultObject struct {
	// The risk result. Valid values:
	//
	// - **0**: Low risk.
	//
	// - **1**: High risk.
	//
	// - **2**: Suspicious.
	//
	// example:
	//
	// 1
	Result *string `json:"Result,omitempty" xml:"Result,omitempty"`
	// The map of risk scores.
	//
	// example:
	//
	// {
	//
	//  "SuspectPSFace": "0.9796",
	//
	//  "SuspectRemake": "0.0000",
	//
	//  "SuspectDeepForgery": "0.9500",
	//
	//  "SuspectAIGCFace": "0.0001"
	//
	//  }
	RiskScore map[string]*string `json:"RiskScore,omitempty" xml:"RiskScore,omitempty"`
	// The risk tags. Multiple tags are separated by commas (,). Valid values:
	//
	// - **SuspectDeepForgery**: Suspected deepfake.
	//
	// - **SuspectPSFace**: Suspected synthetic attack.
	//
	// - **SuspectWarterMark**: Suspected watermark.
	//
	// - **SuspectTemple**: Suspected template attack.
	//
	// - **SuspectAIGCFace**: Suspected AI-generated face.
	//
	// - **SuspectRemake**: Suspected recaptured face.
	//
	// example:
	//
	// SuspectDeepForgery,SuspectWarterMark
	RiskTag *string `json:"RiskTag,omitempty" xml:"RiskTag,omitempty"`
	// The unique identifier of the authentication request.
	//
	// example:
	//
	// hksb7ba1b28130d24e015d69********
	TransactionId *string `json:"TransactionId,omitempty" xml:"TransactionId,omitempty"`
}

func (s DeepfakeDetectIntlResponseBodyResultObject) String() string {
	return dara.Prettify(s)
}

func (s DeepfakeDetectIntlResponseBodyResultObject) GoString() string {
	return s.String()
}

func (s *DeepfakeDetectIntlResponseBodyResultObject) GetResult() *string {
	return s.Result
}

func (s *DeepfakeDetectIntlResponseBodyResultObject) GetRiskScore() map[string]*string {
	return s.RiskScore
}

func (s *DeepfakeDetectIntlResponseBodyResultObject) GetRiskTag() *string {
	return s.RiskTag
}

func (s *DeepfakeDetectIntlResponseBodyResultObject) GetTransactionId() *string {
	return s.TransactionId
}

func (s *DeepfakeDetectIntlResponseBodyResultObject) SetResult(v string) *DeepfakeDetectIntlResponseBodyResultObject {
	s.Result = &v
	return s
}

func (s *DeepfakeDetectIntlResponseBodyResultObject) SetRiskScore(v map[string]*string) *DeepfakeDetectIntlResponseBodyResultObject {
	s.RiskScore = v
	return s
}

func (s *DeepfakeDetectIntlResponseBodyResultObject) SetRiskTag(v string) *DeepfakeDetectIntlResponseBodyResultObject {
	s.RiskTag = &v
	return s
}

func (s *DeepfakeDetectIntlResponseBodyResultObject) SetTransactionId(v string) *DeepfakeDetectIntlResponseBodyResultObject {
	s.TransactionId = &v
	return s
}

func (s *DeepfakeDetectIntlResponseBodyResultObject) Validate() error {
	return dara.Validate(s)
}

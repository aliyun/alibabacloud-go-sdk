// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFaceAttributeCheckResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *FaceAttributeCheckResponseBody
	GetCode() *string
	SetMessage(v string) *FaceAttributeCheckResponseBody
	GetMessage() *string
	SetRequestId(v string) *FaceAttributeCheckResponseBody
	GetRequestId() *string
	SetResult(v *FaceAttributeCheckResponseBodyResult) *FaceAttributeCheckResponseBody
	GetResult() *FaceAttributeCheckResponseBodyResult
}

type FaceAttributeCheckResponseBody struct {
	Code      *string                               `json:"Code,omitempty" xml:"Code,omitempty"`
	Message   *string                               `json:"Message,omitempty" xml:"Message,omitempty"`
	RequestId *string                               `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Result    *FaceAttributeCheckResponseBodyResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Struct"`
}

func (s FaceAttributeCheckResponseBody) String() string {
	return dara.Prettify(s)
}

func (s FaceAttributeCheckResponseBody) GoString() string {
	return s.String()
}

func (s *FaceAttributeCheckResponseBody) GetCode() *string {
	return s.Code
}

func (s *FaceAttributeCheckResponseBody) GetMessage() *string {
	return s.Message
}

func (s *FaceAttributeCheckResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *FaceAttributeCheckResponseBody) GetResult() *FaceAttributeCheckResponseBodyResult {
	return s.Result
}

func (s *FaceAttributeCheckResponseBody) SetCode(v string) *FaceAttributeCheckResponseBody {
	s.Code = &v
	return s
}

func (s *FaceAttributeCheckResponseBody) SetMessage(v string) *FaceAttributeCheckResponseBody {
	s.Message = &v
	return s
}

func (s *FaceAttributeCheckResponseBody) SetRequestId(v string) *FaceAttributeCheckResponseBody {
	s.RequestId = &v
	return s
}

func (s *FaceAttributeCheckResponseBody) SetResult(v *FaceAttributeCheckResponseBodyResult) *FaceAttributeCheckResponseBody {
	s.Result = v
	return s
}

func (s *FaceAttributeCheckResponseBody) Validate() error {
	if s.Result != nil {
		if err := s.Result.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type FaceAttributeCheckResponseBodyResult struct {
	FaceAttributeInfo *string `json:"FaceAttributeInfo,omitempty" xml:"FaceAttributeInfo,omitempty"`
	Passed            *string `json:"Passed,omitempty" xml:"Passed,omitempty"`
	SubCode           *string `json:"SubCode,omitempty" xml:"SubCode,omitempty"`
	TransactionId     *string `json:"TransactionId,omitempty" xml:"TransactionId,omitempty"`
}

func (s FaceAttributeCheckResponseBodyResult) String() string {
	return dara.Prettify(s)
}

func (s FaceAttributeCheckResponseBodyResult) GoString() string {
	return s.String()
}

func (s *FaceAttributeCheckResponseBodyResult) GetFaceAttributeInfo() *string {
	return s.FaceAttributeInfo
}

func (s *FaceAttributeCheckResponseBodyResult) GetPassed() *string {
	return s.Passed
}

func (s *FaceAttributeCheckResponseBodyResult) GetSubCode() *string {
	return s.SubCode
}

func (s *FaceAttributeCheckResponseBodyResult) GetTransactionId() *string {
	return s.TransactionId
}

func (s *FaceAttributeCheckResponseBodyResult) SetFaceAttributeInfo(v string) *FaceAttributeCheckResponseBodyResult {
	s.FaceAttributeInfo = &v
	return s
}

func (s *FaceAttributeCheckResponseBodyResult) SetPassed(v string) *FaceAttributeCheckResponseBodyResult {
	s.Passed = &v
	return s
}

func (s *FaceAttributeCheckResponseBodyResult) SetSubCode(v string) *FaceAttributeCheckResponseBodyResult {
	s.SubCode = &v
	return s
}

func (s *FaceAttributeCheckResponseBodyResult) SetTransactionId(v string) *FaceAttributeCheckResponseBodyResult {
	s.TransactionId = &v
	return s
}

func (s *FaceAttributeCheckResponseBodyResult) Validate() error {
	return dara.Validate(s)
}

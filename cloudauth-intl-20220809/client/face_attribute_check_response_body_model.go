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
	// The return code.
	//
	// example:
	//
	// Success
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The return message.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 86C40EC3-5940-5F47-995C-BFE90B70E540
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The return result.
	//
	// example:
	//
	// {
	//
	//     "Passed": "Y",
	//
	//     "FaceAttributeInfo": "{\"glasses\":0,\"tattoo\":0,\"expression\":0,\"gender\":1,\"smoking\":0,\"hat\":0,\"env\":\"other\",\"age\":37,\"others\":0,\"mask\":0}",
	//
	//     "SubCode": "200",
	//
	//     "TransactionId": "hk573be80f944d95ac812e0*******"
	//
	//   }
	Result *FaceAttributeCheckResponseBodyResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Struct"`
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
	// Detects the facial attributes of the primary face in the uploaded image. The primary face is the one closest to the camera, with the largest facial area, and clearly visible. The detection result is returned as a string for decision-making.
	//
	// The returned fields are defined as follows:
	//
	// **gender**: The gender of the primary person. A value of 1 indicates male, and 0 indicates female.
	//
	// **glasses**: Indicates whether the primary person is wearing glasses. A value of 1 indicates that glasses are detected, and 0 indicates that no glasses are detected.
	//
	// **hat**: Indicates whether the primary person is wearing a hat, including a headscarf or veil. A value of 1 indicates that a hat is detected, and 0 indicates that no hat is detected.
	//
	// **mask**: Indicates whether the primary person is wearing a mask. A value of 1 indicates that a mask is detected, and 0 indicates that no mask is detected.
	//
	// **tattoo**: Indicates whether the primary person has a visible tattoo. A value of 1 indicates that a tattoo is detected, and 0 indicates that no tattoo is detected.
	//
	// **smoking**: Indicates whether the primary person is smoking. A value of 1 indicates that smoking is detected, and 0 indicates that no smoking is detected.
	//
	// **others**: Indicates whether other people appear in the image besides the primary person. A value of 1 indicates that other people are detected, and 0 indicates that no other people are detected.
	//
	// **env**: The environment where the primary person is located, such as an office, factory, hospital, or inside a vehicle. Valid values: office, hospital, factory, vehical, and other.
	//
	// **expression**: Indicates whether the primary person has an exaggerated expression, which refers to a strong facial expression that significantly differs from a natural or calm state. A value of 1 indicates that an exaggerated expression is detected, and 0 indicates that no exaggerated expression is detected.
	//
	// **age**: The actual age in years of the primary person.
	//
	// example:
	//
	// {
	//
	//         gender: 1
	//
	//         glasses: 0
	//
	//         hat: 1
	//
	//         mask: 1
	//
	//         tattoo: 0
	//
	//         smoking: 0
	//
	//         others: 1
	//
	//         env：office
	//
	//         expression：1
	//
	//         age：16
	//
	// }
	FaceAttributeInfo *string `json:"FaceAttributeInfo,omitempty" xml:"FaceAttributeInfo,omitempty"`
	// Indicates whether the authentication is passed. Valid values:
	//
	// - Y: Passed.
	//
	// - N: Not passed.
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
	// hk573be80f944d95ac812e0*******a8
	TransactionId *string `json:"TransactionId,omitempty" xml:"TransactionId,omitempty"`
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

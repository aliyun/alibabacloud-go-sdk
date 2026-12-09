// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddressVerifyProResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *AddressVerifyProResponseBody
	GetCode() *string
	SetMessage(v string) *AddressVerifyProResponseBody
	GetMessage() *string
	SetRequestId(v string) *AddressVerifyProResponseBody
	GetRequestId() *string
	SetResult(v *AddressVerifyProResponseBodyResult) *AddressVerifyProResponseBody
	GetResult() *AddressVerifyProResponseBodyResult
}

type AddressVerifyProResponseBody struct {
	// example:
	//
	// Success
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// example:
	//
	// 01A1E751-1CB0-5133-AD39-3AC838F30784
	RequestId *string                             `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Result    *AddressVerifyProResponseBodyResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Struct"`
}

func (s AddressVerifyProResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AddressVerifyProResponseBody) GoString() string {
	return s.String()
}

func (s *AddressVerifyProResponseBody) GetCode() *string {
	return s.Code
}

func (s *AddressVerifyProResponseBody) GetMessage() *string {
	return s.Message
}

func (s *AddressVerifyProResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AddressVerifyProResponseBody) GetResult() *AddressVerifyProResponseBodyResult {
	return s.Result
}

func (s *AddressVerifyProResponseBody) SetCode(v string) *AddressVerifyProResponseBody {
	s.Code = &v
	return s
}

func (s *AddressVerifyProResponseBody) SetMessage(v string) *AddressVerifyProResponseBody {
	s.Message = &v
	return s
}

func (s *AddressVerifyProResponseBody) SetRequestId(v string) *AddressVerifyProResponseBody {
	s.RequestId = &v
	return s
}

func (s *AddressVerifyProResponseBody) SetResult(v *AddressVerifyProResponseBodyResult) *AddressVerifyProResponseBody {
	s.Result = v
	return s
}

func (s *AddressVerifyProResponseBody) Validate() error {
	if s.Result != nil {
		if err := s.Result.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type AddressVerifyProResponseBodyResult struct {
	// example:
	//
	// 1
	BizCode *string `json:"BizCode,omitempty" xml:"BizCode,omitempty"`
	// example:
	//
	// hksb7ba1b28130d24e015d694361****
	TransactionId *string `json:"TransactionId,omitempty" xml:"TransactionId,omitempty"`
}

func (s AddressVerifyProResponseBodyResult) String() string {
	return dara.Prettify(s)
}

func (s AddressVerifyProResponseBodyResult) GoString() string {
	return s.String()
}

func (s *AddressVerifyProResponseBodyResult) GetBizCode() *string {
	return s.BizCode
}

func (s *AddressVerifyProResponseBodyResult) GetTransactionId() *string {
	return s.TransactionId
}

func (s *AddressVerifyProResponseBodyResult) SetBizCode(v string) *AddressVerifyProResponseBodyResult {
	s.BizCode = &v
	return s
}

func (s *AddressVerifyProResponseBodyResult) SetTransactionId(v string) *AddressVerifyProResponseBodyResult {
	s.TransactionId = &v
	return s
}

func (s *AddressVerifyProResponseBodyResult) Validate() error {
	return dara.Validate(s)
}

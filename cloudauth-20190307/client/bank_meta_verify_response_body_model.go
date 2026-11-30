// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBankMetaVerifyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *BankMetaVerifyResponseBody
	GetCode() *string
	SetMessage(v string) *BankMetaVerifyResponseBody
	GetMessage() *string
	SetRequestId(v string) *BankMetaVerifyResponseBody
	GetRequestId() *string
	SetResultObject(v *BankMetaVerifyResponseBodyResultObject) *BankMetaVerifyResponseBody
	GetResultObject() *BankMetaVerifyResponseBodyResultObject
}

type BankMetaVerifyResponseBody struct {
	// The return code. A value of 200 indicates success, and other values indicate failure.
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
	// 473469C7-A***B-A3DC0DE3C83E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The returned result information.
	ResultObject *BankMetaVerifyResponseBodyResultObject `json:"ResultObject,omitempty" xml:"ResultObject,omitempty" type:"Struct"`
}

func (s BankMetaVerifyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s BankMetaVerifyResponseBody) GoString() string {
	return s.String()
}

func (s *BankMetaVerifyResponseBody) GetCode() *string {
	return s.Code
}

func (s *BankMetaVerifyResponseBody) GetMessage() *string {
	return s.Message
}

func (s *BankMetaVerifyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *BankMetaVerifyResponseBody) GetResultObject() *BankMetaVerifyResponseBodyResultObject {
	return s.ResultObject
}

func (s *BankMetaVerifyResponseBody) SetCode(v string) *BankMetaVerifyResponseBody {
	s.Code = &v
	return s
}

func (s *BankMetaVerifyResponseBody) SetMessage(v string) *BankMetaVerifyResponseBody {
	s.Message = &v
	return s
}

func (s *BankMetaVerifyResponseBody) SetRequestId(v string) *BankMetaVerifyResponseBody {
	s.RequestId = &v
	return s
}

func (s *BankMetaVerifyResponseBody) SetResultObject(v *BankMetaVerifyResponseBodyResultObject) *BankMetaVerifyResponseBody {
	s.ResultObject = v
	return s
}

func (s *BankMetaVerifyResponseBody) Validate() error {
	if s.ResultObject != nil {
		if err := s.ResultObject.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type BankMetaVerifyResponseBodyResultObject struct {
	// The verification result. Valid values:
	//
	// - 1: The verification is consistent. You are billed for this result.
	//
	// - 2: The verification is inconsistent. You are billed for this result.
	//
	// - 3: No record is found. You are not billed for this result.
	//
	// example:
	//
	// 1
	BizCode *string `json:"BizCode,omitempty" xml:"BizCode,omitempty"`
	// The verification details. Valid values:
	//
	// - **101**: The verification is passed.
	//
	// - **201**: The authentication information is inconsistent. The cardholder information is incorrect.
	//
	// - **202**: The authentication information is inconsistent. The bank card is not enabled for authenticated payment.
	//
	// - **203**: The authentication information is inconsistent. The bank card has expired.
	//
	// - **204**: The authentication information is inconsistent. The bank card is restricted.
	//
	// - **205**: The authentication information is inconsistent. The bank card has been confiscated.
	//
	// - **206**: The authentication information is inconsistent. The bank card is invalid.
	//
	// - **207**: The authentication information is inconsistent. The bank card has no corresponding issuing bank.
	//
	// - **208**: The authentication information is inconsistent. The bank card is not initialized or is a dormant card.
	//
	// - **209**: The authentication information is inconsistent. The bank card is a fraudulent or captured card.
	//
	// - **210**: The authentication information is inconsistent. The bank card has been reported as lost.
	//
	// - **211**: The authentication information is inconsistent. The number of incorrect password attempts has exceeded the limit.
	//
	// - **212**: The authentication information is inconsistent. The issuing bank does not support this transaction.
	//
	// - **213**: The authentication information is inconsistent. The card status is abnormal or the card is invalid.
	//
	// - **214**: The authentication information is inconsistent. No mobile phone number is reserved.
	//
	// - **215**: The authentication information is inconsistent. The entered password, expiration date, or CVN2 is incorrect.
	//
	// - **216**: The authentication information is inconsistent. Other card exceptions occurred.
	//
	// - **301**: The verification cannot be performed. The bank card does not support this service.
	//
	// - **302**: The verification cannot be performed. The verification failed or the bank rejected the verification. Contact the issuing bank.
	//
	// - **303**: The verification cannot be performed. The bank card does not support mobile phone number verification.
	//
	// - **304**: The verification cannot be performed. The bank card number is incorrect.
	//
	// - **305**: The verification cannot be performed. Other reasons.
	//
	// - **306**: The verification cannot be performed. The number of verification attempts has exceeded the limit.
	//
	// example:
	//
	// 101
	SubCode *string `json:"SubCode,omitempty" xml:"SubCode,omitempty"`
}

func (s BankMetaVerifyResponseBodyResultObject) String() string {
	return dara.Prettify(s)
}

func (s BankMetaVerifyResponseBodyResultObject) GoString() string {
	return s.String()
}

func (s *BankMetaVerifyResponseBodyResultObject) GetBizCode() *string {
	return s.BizCode
}

func (s *BankMetaVerifyResponseBodyResultObject) GetSubCode() *string {
	return s.SubCode
}

func (s *BankMetaVerifyResponseBodyResultObject) SetBizCode(v string) *BankMetaVerifyResponseBodyResultObject {
	s.BizCode = &v
	return s
}

func (s *BankMetaVerifyResponseBodyResultObject) SetSubCode(v string) *BankMetaVerifyResponseBodyResultObject {
	s.SubCode = &v
	return s
}

func (s *BankMetaVerifyResponseBodyResultObject) Validate() error {
	return dara.Validate(s)
}

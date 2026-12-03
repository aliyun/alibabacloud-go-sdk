// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckSmsVerifyCodeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *CheckSmsVerifyCodeResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *CheckSmsVerifyCodeResponseBody
	GetCode() *string
	SetMessage(v string) *CheckSmsVerifyCodeResponseBody
	GetMessage() *string
	SetModel(v *CheckSmsVerifyCodeResponseBodyModel) *CheckSmsVerifyCodeResponseBody
	GetModel() *CheckSmsVerifyCodeResponseBodyModel
	SetRequestId(v string) *CheckSmsVerifyCodeResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CheckSmsVerifyCodeResponseBody
	GetSuccess() *bool
}

type CheckSmsVerifyCodeResponseBody struct {
	// The details of the access denial.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The status code of the API request.
	//
	// - A value of OK indicates that the request succeeded.
	//
	// - For other error codes, see [Return codes](https://www.alibabacloud.com/help/en/pnvs/developer-reference/api-return-code).
	//
	// <notice>A successful API request does not mean that the SMS verification code verification succeeded. The verification result is subject only to the return value of the `Model.VerifyResult` parameter.</notice>
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The description of the status code.
	//
	// example:
	//
	// Success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request result data.
	Model *CheckSmsVerifyCodeResponseBodyModel `json:"Model,omitempty" xml:"Model,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// CF8854E5-DB21-3E5D-A9B1-DDC752FD7384
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the API call succeeded. Valid values:
	//
	// - true: The API call succeeded.
	//
	// - false: The API call failed.
	//
	// <notice>A successful API call does not mean that the SMS verification code verification succeeded. The verification result is subject only to the return value of the `Model.VerifyResult` parameter.</notice>
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CheckSmsVerifyCodeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CheckSmsVerifyCodeResponseBody) GoString() string {
	return s.String()
}

func (s *CheckSmsVerifyCodeResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *CheckSmsVerifyCodeResponseBody) GetCode() *string {
	return s.Code
}

func (s *CheckSmsVerifyCodeResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CheckSmsVerifyCodeResponseBody) GetModel() *CheckSmsVerifyCodeResponseBodyModel {
	return s.Model
}

func (s *CheckSmsVerifyCodeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CheckSmsVerifyCodeResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CheckSmsVerifyCodeResponseBody) SetAccessDeniedDetail(v string) *CheckSmsVerifyCodeResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *CheckSmsVerifyCodeResponseBody) SetCode(v string) *CheckSmsVerifyCodeResponseBody {
	s.Code = &v
	return s
}

func (s *CheckSmsVerifyCodeResponseBody) SetMessage(v string) *CheckSmsVerifyCodeResponseBody {
	s.Message = &v
	return s
}

func (s *CheckSmsVerifyCodeResponseBody) SetModel(v *CheckSmsVerifyCodeResponseBodyModel) *CheckSmsVerifyCodeResponseBody {
	s.Model = v
	return s
}

func (s *CheckSmsVerifyCodeResponseBody) SetRequestId(v string) *CheckSmsVerifyCodeResponseBody {
	s.RequestId = &v
	return s
}

func (s *CheckSmsVerifyCodeResponseBody) SetSuccess(v bool) *CheckSmsVerifyCodeResponseBody {
	s.Success = &v
	return s
}

func (s *CheckSmsVerifyCodeResponseBody) Validate() error {
	if s.Model != nil {
		if err := s.Model.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CheckSmsVerifyCodeResponseBodyModel struct {
	// The external serial number.
	//
	// example:
	//
	// 1212312
	OutId *string `json:"OutId,omitempty" xml:"OutId,omitempty"`
	// The SMS verification code verification result. Valid values:
	//
	// - PASS: The SMS verification code verification succeeded.
	//
	// - UNKNOWN: The SMS verification code verification failed.
	//
	// example:
	//
	// PASS
	VerifyResult *string `json:"VerifyResult,omitempty" xml:"VerifyResult,omitempty"`
}

func (s CheckSmsVerifyCodeResponseBodyModel) String() string {
	return dara.Prettify(s)
}

func (s CheckSmsVerifyCodeResponseBodyModel) GoString() string {
	return s.String()
}

func (s *CheckSmsVerifyCodeResponseBodyModel) GetOutId() *string {
	return s.OutId
}

func (s *CheckSmsVerifyCodeResponseBodyModel) GetVerifyResult() *string {
	return s.VerifyResult
}

func (s *CheckSmsVerifyCodeResponseBodyModel) SetOutId(v string) *CheckSmsVerifyCodeResponseBodyModel {
	s.OutId = &v
	return s
}

func (s *CheckSmsVerifyCodeResponseBodyModel) SetVerifyResult(v string) *CheckSmsVerifyCodeResponseBodyModel {
	s.VerifyResult = &v
	return s
}

func (s *CheckSmsVerifyCodeResponseBodyModel) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSendSmsVerifyCodeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *SendSmsVerifyCodeResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *SendSmsVerifyCodeResponseBody
	GetCode() *string
	SetMessage(v string) *SendSmsVerifyCodeResponseBody
	GetMessage() *string
	SetModel(v *SendSmsVerifyCodeResponseBodyModel) *SendSmsVerifyCodeResponseBody
	GetModel() *SendSmsVerifyCodeResponseBodyModel
	SetRequestId(v string) *SendSmsVerifyCodeResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SendSmsVerifyCodeResponseBody
	GetSuccess() *bool
}

type SendSmsVerifyCodeResponseBody struct {
	// The details of the access denial.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The request status code. A value of OK indicates that the request is successful. For other error codes, refer to [List of return codes](https://www.alibabacloud.com/help/en/pnvs/developer-reference/api-return-code).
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
	Model *SendSmsVerifyCodeResponseBodyModel `json:"Model,omitempty" xml:"Model,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// CC3BB6D2-2FDF-4321-9DCE-B38165CE4C47
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - **true**: The request is successful.
	//
	// - **false**: The request fails.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s SendSmsVerifyCodeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SendSmsVerifyCodeResponseBody) GoString() string {
	return s.String()
}

func (s *SendSmsVerifyCodeResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *SendSmsVerifyCodeResponseBody) GetCode() *string {
	return s.Code
}

func (s *SendSmsVerifyCodeResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SendSmsVerifyCodeResponseBody) GetModel() *SendSmsVerifyCodeResponseBodyModel {
	return s.Model
}

func (s *SendSmsVerifyCodeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SendSmsVerifyCodeResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SendSmsVerifyCodeResponseBody) SetAccessDeniedDetail(v string) *SendSmsVerifyCodeResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *SendSmsVerifyCodeResponseBody) SetCode(v string) *SendSmsVerifyCodeResponseBody {
	s.Code = &v
	return s
}

func (s *SendSmsVerifyCodeResponseBody) SetMessage(v string) *SendSmsVerifyCodeResponseBody {
	s.Message = &v
	return s
}

func (s *SendSmsVerifyCodeResponseBody) SetModel(v *SendSmsVerifyCodeResponseBodyModel) *SendSmsVerifyCodeResponseBody {
	s.Model = v
	return s
}

func (s *SendSmsVerifyCodeResponseBody) SetRequestId(v string) *SendSmsVerifyCodeResponseBody {
	s.RequestId = &v
	return s
}

func (s *SendSmsVerifyCodeResponseBody) SetSuccess(v bool) *SendSmsVerifyCodeResponseBody {
	s.Success = &v
	return s
}

func (s *SendSmsVerifyCodeResponseBody) Validate() error {
	if s.Model != nil {
		if err := s.Model.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SendSmsVerifyCodeResponseBodyModel struct {
	// The business ID.
	//
	// example:
	//
	// 112231421412414124123^4
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The external serial number.
	//
	// example:
	//
	// 1231231313
	OutId *string `json:"OutId,omitempty" xml:"OutId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// a3671ccf-0102-4c8e-8797-a3678e091d09
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The verification code.
	//
	// example:
	//
	// 4232
	VerifyCode *string `json:"VerifyCode,omitempty" xml:"VerifyCode,omitempty"`
}

func (s SendSmsVerifyCodeResponseBodyModel) String() string {
	return dara.Prettify(s)
}

func (s SendSmsVerifyCodeResponseBodyModel) GoString() string {
	return s.String()
}

func (s *SendSmsVerifyCodeResponseBodyModel) GetBizId() *string {
	return s.BizId
}

func (s *SendSmsVerifyCodeResponseBodyModel) GetOutId() *string {
	return s.OutId
}

func (s *SendSmsVerifyCodeResponseBodyModel) GetRequestId() *string {
	return s.RequestId
}

func (s *SendSmsVerifyCodeResponseBodyModel) GetVerifyCode() *string {
	return s.VerifyCode
}

func (s *SendSmsVerifyCodeResponseBodyModel) SetBizId(v string) *SendSmsVerifyCodeResponseBodyModel {
	s.BizId = &v
	return s
}

func (s *SendSmsVerifyCodeResponseBodyModel) SetOutId(v string) *SendSmsVerifyCodeResponseBodyModel {
	s.OutId = &v
	return s
}

func (s *SendSmsVerifyCodeResponseBodyModel) SetRequestId(v string) *SendSmsVerifyCodeResponseBodyModel {
	s.RequestId = &v
	return s
}

func (s *SendSmsVerifyCodeResponseBodyModel) SetVerifyCode(v string) *SendSmsVerifyCodeResponseBodyModel {
	s.VerifyCode = &v
	return s
}

func (s *SendSmsVerifyCodeResponseBodyModel) Validate() error {
	return dara.Validate(s)
}

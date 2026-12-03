// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateRCSSignatureResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAccessDeniedDetail(v string) *UpdateRCSSignatureResponseBody
	GetAccessDeniedDetail() *string
	SetCode(v string) *UpdateRCSSignatureResponseBody
	GetCode() *string
	SetData(v bool) *UpdateRCSSignatureResponseBody
	GetData() *bool
	SetMessage(v string) *UpdateRCSSignatureResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateRCSSignatureResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateRCSSignatureResponseBody
	GetSuccess() *bool
}

type UpdateRCSSignatureResponseBody struct {
	// The details about the access denial.
	//
	// example:
	//
	// None
	AccessDeniedDetail *string `json:"AccessDeniedDetail,omitempty" xml:"AccessDeniedDetail,omitempty"`
	// The request status code. A value of OK indicates that the request was successful.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// Indicates whether the edit was successful.
	//
	// example:
	//
	// true
	Data *bool `json:"Data,omitempty" xml:"Data,omitempty"`
	// The description of the status code.
	//
	// example:
	//
	// OK
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// A90E4451-FED7-49D2-87C8-00700A8C4D0D
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful.
	//
	// - **true**: The call was successful.
	//
	// - **false**: The call failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UpdateRCSSignatureResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateRCSSignatureResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateRCSSignatureResponseBody) GetAccessDeniedDetail() *string {
	return s.AccessDeniedDetail
}

func (s *UpdateRCSSignatureResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateRCSSignatureResponseBody) GetData() *bool {
	return s.Data
}

func (s *UpdateRCSSignatureResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateRCSSignatureResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateRCSSignatureResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateRCSSignatureResponseBody) SetAccessDeniedDetail(v string) *UpdateRCSSignatureResponseBody {
	s.AccessDeniedDetail = &v
	return s
}

func (s *UpdateRCSSignatureResponseBody) SetCode(v string) *UpdateRCSSignatureResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateRCSSignatureResponseBody) SetData(v bool) *UpdateRCSSignatureResponseBody {
	s.Data = &v
	return s
}

func (s *UpdateRCSSignatureResponseBody) SetMessage(v string) *UpdateRCSSignatureResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateRCSSignatureResponseBody) SetRequestId(v string) *UpdateRCSSignatureResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateRCSSignatureResponseBody) SetSuccess(v bool) *UpdateRCSSignatureResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateRCSSignatureResponseBody) Validate() error {
	return dara.Validate(s)
}

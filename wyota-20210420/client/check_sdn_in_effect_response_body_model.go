// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckSdnInEffectResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CheckSdnInEffectResponseBody
	GetCode() *string
	SetData(v string) *CheckSdnInEffectResponseBody
	GetData() *string
	SetHttpStatusCode(v int32) *CheckSdnInEffectResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CheckSdnInEffectResponseBody
	GetMessage() *string
	SetRequestId(v string) *CheckSdnInEffectResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CheckSdnInEffectResponseBody
	GetSuccess() *bool
}

type CheckSdnInEffectResponseBody struct {
	// The status code that indicates the business processing result. If the call fails, you can use this code and the error message to troubleshoot the issue.
	//
	// example:
	//
	// PARAM_ERROR
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The check result for the current effective scope of the SDN configuration.
	//
	// example:
	//
	// FULL
	Data *string `json:"Data,omitempty" xml:"Data,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 400
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The error message returned when the call fails.
	//
	// example:
	//
	// parameter error
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID used to trace the call.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. Valid values:
	//
	// - true: The call was successful.
	//
	// - false: The call failed.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s CheckSdnInEffectResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CheckSdnInEffectResponseBody) GoString() string {
	return s.String()
}

func (s *CheckSdnInEffectResponseBody) GetCode() *string {
	return s.Code
}

func (s *CheckSdnInEffectResponseBody) GetData() *string {
	return s.Data
}

func (s *CheckSdnInEffectResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CheckSdnInEffectResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CheckSdnInEffectResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CheckSdnInEffectResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CheckSdnInEffectResponseBody) SetCode(v string) *CheckSdnInEffectResponseBody {
	s.Code = &v
	return s
}

func (s *CheckSdnInEffectResponseBody) SetData(v string) *CheckSdnInEffectResponseBody {
	s.Data = &v
	return s
}

func (s *CheckSdnInEffectResponseBody) SetHttpStatusCode(v int32) *CheckSdnInEffectResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CheckSdnInEffectResponseBody) SetMessage(v string) *CheckSdnInEffectResponseBody {
	s.Message = &v
	return s
}

func (s *CheckSdnInEffectResponseBody) SetRequestId(v string) *CheckSdnInEffectResponseBody {
	s.RequestId = &v
	return s
}

func (s *CheckSdnInEffectResponseBody) SetSuccess(v bool) *CheckSdnInEffectResponseBody {
	s.Success = &v
	return s
}

func (s *CheckSdnInEffectResponseBody) Validate() error {
	return dara.Validate(s)
}

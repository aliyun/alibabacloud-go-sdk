// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAutoUpgradeInOneGroupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *AutoUpgradeInOneGroupResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *AutoUpgradeInOneGroupResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *AutoUpgradeInOneGroupResponseBody
	GetMessage() *string
	SetRequestId(v string) *AutoUpgradeInOneGroupResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *AutoUpgradeInOneGroupResponseBody
	GetSuccess() *bool
}

type AutoUpgradeInOneGroupResponseBody struct {
	// The status code that indicates the business processing result. If the call fails, you can troubleshoot the issue by using this code and the error message.
	//
	// example:
	//
	// PARAM_ERROR
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 400
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The error message returned if the call fails.
	//
	// example:
	//
	// parameter error
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ID of the request, which is used to trace the call.
	//
	// example:
	//
	// 00000000-0000-4000-8000-000000000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call was successful. A value of true indicates success, and a value of false indicates failure.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s AutoUpgradeInOneGroupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s AutoUpgradeInOneGroupResponseBody) GoString() string {
	return s.String()
}

func (s *AutoUpgradeInOneGroupResponseBody) GetCode() *string {
	return s.Code
}

func (s *AutoUpgradeInOneGroupResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *AutoUpgradeInOneGroupResponseBody) GetMessage() *string {
	return s.Message
}

func (s *AutoUpgradeInOneGroupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *AutoUpgradeInOneGroupResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *AutoUpgradeInOneGroupResponseBody) SetCode(v string) *AutoUpgradeInOneGroupResponseBody {
	s.Code = &v
	return s
}

func (s *AutoUpgradeInOneGroupResponseBody) SetHttpStatusCode(v int32) *AutoUpgradeInOneGroupResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *AutoUpgradeInOneGroupResponseBody) SetMessage(v string) *AutoUpgradeInOneGroupResponseBody {
	s.Message = &v
	return s
}

func (s *AutoUpgradeInOneGroupResponseBody) SetRequestId(v string) *AutoUpgradeInOneGroupResponseBody {
	s.RequestId = &v
	return s
}

func (s *AutoUpgradeInOneGroupResponseBody) SetSuccess(v bool) *AutoUpgradeInOneGroupResponseBody {
	s.Success = &v
	return s
}

func (s *AutoUpgradeInOneGroupResponseBody) Validate() error {
	return dara.Validate(s)
}

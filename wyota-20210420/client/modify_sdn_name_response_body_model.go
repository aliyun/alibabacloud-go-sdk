// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifySdnNameResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ModifySdnNameResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *ModifySdnNameResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *ModifySdnNameResponseBody
	GetMessage() *string
	SetRequestId(v string) *ModifySdnNameResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ModifySdnNameResponseBody
	GetSuccess() *bool
}

type ModifySdnNameResponseBody struct {
	// The status code that indicates the business processing result. If the call fails, you can use this code along with the error message for troubleshooting.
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
	// The error message returned when the call fails.
	//
	// example:
	//
	// parameter error
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ID of the request.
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

func (s ModifySdnNameResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifySdnNameResponseBody) GoString() string {
	return s.String()
}

func (s *ModifySdnNameResponseBody) GetCode() *string {
	return s.Code
}

func (s *ModifySdnNameResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ModifySdnNameResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ModifySdnNameResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifySdnNameResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ModifySdnNameResponseBody) SetCode(v string) *ModifySdnNameResponseBody {
	s.Code = &v
	return s
}

func (s *ModifySdnNameResponseBody) SetHttpStatusCode(v int32) *ModifySdnNameResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ModifySdnNameResponseBody) SetMessage(v string) *ModifySdnNameResponseBody {
	s.Message = &v
	return s
}

func (s *ModifySdnNameResponseBody) SetRequestId(v string) *ModifySdnNameResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifySdnNameResponseBody) SetSuccess(v bool) *ModifySdnNameResponseBody {
	s.Success = &v
	return s
}

func (s *ModifySdnNameResponseBody) Validate() error {
	return dara.Validate(s)
}

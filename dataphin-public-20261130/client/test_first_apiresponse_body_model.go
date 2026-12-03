// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTestFirstAPIResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *TestFirstAPIResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *TestFirstAPIResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *TestFirstAPIResponseBody
	GetMessage() *string
	SetRequestId(v string) *TestFirstAPIResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *TestFirstAPIResponseBody
	GetSuccess() *bool
}

type TestFirstAPIResponseBody struct {
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// example:
	//
	// internal error
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// example:
	//
	// 82E78D6B-AA8F-1FEF-8AA3-5C9DA2A79140
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success   *bool   `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s TestFirstAPIResponseBody) String() string {
	return dara.Prettify(s)
}

func (s TestFirstAPIResponseBody) GoString() string {
	return s.String()
}

func (s *TestFirstAPIResponseBody) GetCode() *string {
	return s.Code
}

func (s *TestFirstAPIResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *TestFirstAPIResponseBody) GetMessage() *string {
	return s.Message
}

func (s *TestFirstAPIResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *TestFirstAPIResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *TestFirstAPIResponseBody) SetCode(v string) *TestFirstAPIResponseBody {
	s.Code = &v
	return s
}

func (s *TestFirstAPIResponseBody) SetHttpStatusCode(v int32) *TestFirstAPIResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *TestFirstAPIResponseBody) SetMessage(v string) *TestFirstAPIResponseBody {
	s.Message = &v
	return s
}

func (s *TestFirstAPIResponseBody) SetRequestId(v string) *TestFirstAPIResponseBody {
	s.RequestId = &v
	return s
}

func (s *TestFirstAPIResponseBody) SetSuccess(v bool) *TestFirstAPIResponseBody {
	s.Success = &v
	return s
}

func (s *TestFirstAPIResponseBody) Validate() error {
	return dara.Validate(s)
}

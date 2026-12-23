// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteResourceWithEnvResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteResourceWithEnvResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *DeleteResourceWithEnvResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *DeleteResourceWithEnvResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteResourceWithEnvResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteResourceWithEnvResponseBody
	GetSuccess() *bool
}

type DeleteResourceWithEnvResponseBody struct {
	// The backend response code.
	//
	// example:
	//
	// OK
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"HttpStatusCode,omitempty" xml:"HttpStatusCode,omitempty"`
	// The backend error details.
	//
	// example:
	//
	// internal error
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 82E78D6B-AA8F-1FEF-8AA3-5C9DA2A79140
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteResourceWithEnvResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteResourceWithEnvResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteResourceWithEnvResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteResourceWithEnvResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *DeleteResourceWithEnvResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteResourceWithEnvResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteResourceWithEnvResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteResourceWithEnvResponseBody) SetCode(v string) *DeleteResourceWithEnvResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteResourceWithEnvResponseBody) SetHttpStatusCode(v int32) *DeleteResourceWithEnvResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *DeleteResourceWithEnvResponseBody) SetMessage(v string) *DeleteResourceWithEnvResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteResourceWithEnvResponseBody) SetRequestId(v string) *DeleteResourceWithEnvResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteResourceWithEnvResponseBody) SetSuccess(v bool) *DeleteResourceWithEnvResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteResourceWithEnvResponseBody) Validate() error {
	return dara.Validate(s)
}

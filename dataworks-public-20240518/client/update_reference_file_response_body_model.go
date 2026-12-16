// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateReferenceFileResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateReferenceFileResponseBody
	GetCode() *string
	SetData(v bool) *UpdateReferenceFileResponseBody
	GetData() *bool
	SetMessage(v string) *UpdateReferenceFileResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateReferenceFileResponseBody
	GetRequestId() *string
}

type UpdateReferenceFileResponseBody struct {
	// The BFF response code. The string value `200` indicates success.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// Indicates that the update task is accepted.
	//
	// example:
	//
	// true
	Data *bool `json:"Data,omitempty" xml:"Data,omitempty"`
	// The BFF request result message. This field may be empty if the request is successful.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0000-ABCD-1234
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateReferenceFileResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateReferenceFileResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateReferenceFileResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateReferenceFileResponseBody) GetData() *bool {
	return s.Data
}

func (s *UpdateReferenceFileResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateReferenceFileResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateReferenceFileResponseBody) SetCode(v string) *UpdateReferenceFileResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateReferenceFileResponseBody) SetData(v bool) *UpdateReferenceFileResponseBody {
	s.Data = &v
	return s
}

func (s *UpdateReferenceFileResponseBody) SetMessage(v string) *UpdateReferenceFileResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateReferenceFileResponseBody) SetRequestId(v string) *UpdateReferenceFileResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateReferenceFileResponseBody) Validate() error {
	return dara.Validate(s)
}

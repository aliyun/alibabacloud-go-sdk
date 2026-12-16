// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteReferenceFileResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteReferenceFileResponseBody
	GetCode() *string
	SetData(v bool) *DeleteReferenceFileResponseBody
	GetData() *bool
	SetMessage(v string) *DeleteReferenceFileResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteReferenceFileResponseBody
	GetRequestId() *string
}

type DeleteReferenceFileResponseBody struct {
	// The BFF response code. The string `200` indicates success.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// Indicates whether the resource file is deleted.
	//
	// example:
	//
	// true
	Data *bool `json:"Data,omitempty" xml:"Data,omitempty"`
	// The description of the BFF request result. This field may be empty if the request is successful.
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

func (s DeleteReferenceFileResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteReferenceFileResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteReferenceFileResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteReferenceFileResponseBody) GetData() *bool {
	return s.Data
}

func (s *DeleteReferenceFileResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteReferenceFileResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteReferenceFileResponseBody) SetCode(v string) *DeleteReferenceFileResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteReferenceFileResponseBody) SetData(v bool) *DeleteReferenceFileResponseBody {
	s.Data = &v
	return s
}

func (s *DeleteReferenceFileResponseBody) SetMessage(v string) *DeleteReferenceFileResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteReferenceFileResponseBody) SetRequestId(v string) *DeleteReferenceFileResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteReferenceFileResponseBody) Validate() error {
	return dara.Validate(s)
}

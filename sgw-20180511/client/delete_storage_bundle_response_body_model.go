// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteStorageBundleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteStorageBundleResponseBody
	GetCode() *string
	SetMessage(v string) *DeleteStorageBundleResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteStorageBundleResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteStorageBundleResponseBody
	GetSuccess() *bool
}

type DeleteStorageBundleResponseBody struct {
	// The status code. A status code of 200 indicates that the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The description of the request result.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 28708A34-83AF-42B8-928B-40E7B3E1D719
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - true: Yes.
	//
	// - false: No.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteStorageBundleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteStorageBundleResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteStorageBundleResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteStorageBundleResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteStorageBundleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteStorageBundleResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteStorageBundleResponseBody) SetCode(v string) *DeleteStorageBundleResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteStorageBundleResponseBody) SetMessage(v string) *DeleteStorageBundleResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteStorageBundleResponseBody) SetRequestId(v string) *DeleteStorageBundleResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteStorageBundleResponseBody) SetSuccess(v bool) *DeleteStorageBundleResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteStorageBundleResponseBody) Validate() error {
	return dara.Validate(s)
}

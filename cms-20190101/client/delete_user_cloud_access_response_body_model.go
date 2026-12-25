// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteUserCloudAccessResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DeleteUserCloudAccessResponseBody
	GetCode() *string
	SetMessage(v string) *DeleteUserCloudAccessResponseBody
	GetMessage() *string
	SetRequestId(v string) *DeleteUserCloudAccessResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteUserCloudAccessResponseBody
	GetSuccess() *bool
}

type DeleteUserCloudAccessResponseBody struct {
	// The business return code. `200` is returned if the deletion is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The operation result message. `success` is returned if the deletion is successful, and an error message is returned if the deletion fails.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 2f97b083-1a64-4ecf-9be7-4d26780563ac
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the deletion is successful. A value of `true` indicates success, and a value of `false` indicates failure.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DeleteUserCloudAccessResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteUserCloudAccessResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteUserCloudAccessResponseBody) GetCode() *string {
	return s.Code
}

func (s *DeleteUserCloudAccessResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DeleteUserCloudAccessResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteUserCloudAccessResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteUserCloudAccessResponseBody) SetCode(v string) *DeleteUserCloudAccessResponseBody {
	s.Code = &v
	return s
}

func (s *DeleteUserCloudAccessResponseBody) SetMessage(v string) *DeleteUserCloudAccessResponseBody {
	s.Message = &v
	return s
}

func (s *DeleteUserCloudAccessResponseBody) SetRequestId(v string) *DeleteUserCloudAccessResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteUserCloudAccessResponseBody) SetSuccess(v bool) *DeleteUserCloudAccessResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteUserCloudAccessResponseBody) Validate() error {
	return dara.Validate(s)
}

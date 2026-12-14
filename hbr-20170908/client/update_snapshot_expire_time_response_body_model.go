// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSnapshotExpireTimeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateSnapshotExpireTimeResponseBody
	GetCode() *string
	SetMessage(v string) *UpdateSnapshotExpireTimeResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateSnapshotExpireTimeResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateSnapshotExpireTimeResponseBody
	GetSuccess() *bool
}

type UpdateSnapshotExpireTimeResponseBody struct {
	// The return code. A value of 200 indicates success.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned message. A value of successful indicates success. If an error occurs, the corresponding error message is returned.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful. Valid values:
	//
	// - true: The request is successful.
	//
	// - false: The request failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UpdateSnapshotExpireTimeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateSnapshotExpireTimeResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateSnapshotExpireTimeResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateSnapshotExpireTimeResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateSnapshotExpireTimeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateSnapshotExpireTimeResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateSnapshotExpireTimeResponseBody) SetCode(v string) *UpdateSnapshotExpireTimeResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateSnapshotExpireTimeResponseBody) SetMessage(v string) *UpdateSnapshotExpireTimeResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateSnapshotExpireTimeResponseBody) SetRequestId(v string) *UpdateSnapshotExpireTimeResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateSnapshotExpireTimeResponseBody) SetSuccess(v bool) *UpdateSnapshotExpireTimeResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateSnapshotExpireTimeResponseBody) Validate() error {
	return dara.Validate(s)
}

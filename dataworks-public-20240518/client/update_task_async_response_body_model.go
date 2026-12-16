// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTaskAsyncResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetOperationId(v string) *UpdateTaskAsyncResponseBody
	GetOperationId() *string
	SetRequestId(v string) *UpdateTaskAsyncResponseBody
	GetRequestId() *string
}

type UpdateTaskAsyncResponseBody struct {
	// The ID of the asynchronous update operation. Pass this ID to the `OperationId` parameter of [GetUpdateTaskResult](https://api.aliyun.com/document/dataworks-public/2024-05-18/GetUpdateTaskResult) to query the update result.
	//
	// example:
	//
	// e15ad21c-b0e9-4792-8f55-b037xxxxxxxx
	OperationId *string `json:"OperationId,omitempty" xml:"OperationId,omitempty"`
	// The unique ID of the request. You can use this ID to troubleshoot issues if an error occurs.
	//
	// example:
	//
	// 10000001
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateTaskAsyncResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateTaskAsyncResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateTaskAsyncResponseBody) GetOperationId() *string {
	return s.OperationId
}

func (s *UpdateTaskAsyncResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateTaskAsyncResponseBody) SetOperationId(v string) *UpdateTaskAsyncResponseBody {
	s.OperationId = &v
	return s
}

func (s *UpdateTaskAsyncResponseBody) SetRequestId(v string) *UpdateTaskAsyncResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateTaskAsyncResponseBody) Validate() error {
	return dara.Validate(s)
}

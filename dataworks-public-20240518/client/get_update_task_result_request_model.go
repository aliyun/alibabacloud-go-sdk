// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetUpdateTaskResultRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOperationId(v string) *GetUpdateTaskResultRequest
	GetOperationId() *string
}

type GetUpdateTaskResultRequest struct {
	// The ID of the asynchronous update operation. You can obtain this ID from the `OperationId` parameter returned by the [UpdateTaskAsync](https://api.aliyun.com/document/dataworks-public/2024-05-18/UpdateTaskAsync) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// e15ad21c-b0e9-4792-8f55-b037xxxxxxxx
	OperationId *string `json:"OperationId,omitempty" xml:"OperationId,omitempty"`
}

func (s GetUpdateTaskResultRequest) String() string {
	return dara.Prettify(s)
}

func (s GetUpdateTaskResultRequest) GoString() string {
	return s.String()
}

func (s *GetUpdateTaskResultRequest) GetOperationId() *string {
	return s.OperationId
}

func (s *GetUpdateTaskResultRequest) SetOperationId(v string) *GetUpdateTaskResultRequest {
	s.OperationId = &v
	return s
}

func (s *GetUpdateTaskResultRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetTaskInstanceLogRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *GetTaskInstanceLogRequest
	GetId() *int64
	SetRunNumber(v int32) *GetTaskInstanceLogRequest
	GetRunNumber() *int32
}

type GetTaskInstanceLogRequest struct {
	// The ID of the task instance. You can obtain the ID from the `PagingInfo.TaskInstances[].Id` parameter returned by the [ListTaskInstances](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListTaskInstances) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1234
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The sequence number of the run to query. The value starts from `1`. You can call the [ListTaskInstances](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListTaskInstances) operation by specifying the instance `Id` and obtain the sequence number from the `PagingInfo.TaskInstances[].RunNumber` parameter in the response. By default, the most recent run is queried.
	//
	// example:
	//
	// 1
	RunNumber *int32 `json:"RunNumber,omitempty" xml:"RunNumber,omitempty"`
}

func (s GetTaskInstanceLogRequest) String() string {
	return dara.Prettify(s)
}

func (s GetTaskInstanceLogRequest) GoString() string {
	return s.String()
}

func (s *GetTaskInstanceLogRequest) GetId() *int64 {
	return s.Id
}

func (s *GetTaskInstanceLogRequest) GetRunNumber() *int32 {
	return s.RunNumber
}

func (s *GetTaskInstanceLogRequest) SetId(v int64) *GetTaskInstanceLogRequest {
	s.Id = &v
	return s
}

func (s *GetTaskInstanceLogRequest) SetRunNumber(v int32) *GetTaskInstanceLogRequest {
	s.RunNumber = &v
	return s
}

func (s *GetTaskInstanceLogRequest) Validate() error {
	return dara.Validate(s)
}

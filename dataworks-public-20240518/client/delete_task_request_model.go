// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v int64) *DeleteTaskRequest
	GetId() *int64
	SetProjectEnv(v string) *DeleteTaskRequest
	GetProjectEnv() *string
}

type DeleteTaskRequest struct {
	// The ID of the task to delete. You can obtain the ID from the `PagingInfo.Tasks[].Id` field returned by the [ListTasks](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListTasks) operation.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1234
	Id *int64 `json:"Id,omitempty" xml:"Id,omitempty"`
	// The workspace environment of the task. A value of `Prod` indicates the production environment, and a value of `Dev` indicates the development environment. Default value: `Prod`.
	//
	// example:
	//
	// Prod
	ProjectEnv *string `json:"ProjectEnv,omitempty" xml:"ProjectEnv,omitempty"`
}

func (s DeleteTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteTaskRequest) GoString() string {
	return s.String()
}

func (s *DeleteTaskRequest) GetId() *int64 {
	return s.Id
}

func (s *DeleteTaskRequest) GetProjectEnv() *string {
	return s.ProjectEnv
}

func (s *DeleteTaskRequest) SetId(v int64) *DeleteTaskRequest {
	s.Id = &v
	return s
}

func (s *DeleteTaskRequest) SetProjectEnv(v string) *DeleteTaskRequest {
	s.ProjectEnv = &v
	return s
}

func (s *DeleteTaskRequest) Validate() error {
	return dara.Validate(s)
}

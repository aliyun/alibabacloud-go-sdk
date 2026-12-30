// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOperatorTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *GetOperatorTaskRequest
	GetDBClusterId() *string
	SetIncludeData(v bool) *GetOperatorTaskRequest
	GetIncludeData() *bool
	SetItemIds(v string) *GetOperatorTaskRequest
	GetItemIds() *string
	SetTaskId(v string) *GetOperatorTaskRequest
	GetTaskId() *string
}

type GetOperatorTaskRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// am-bp19aaaaaa****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// example:
	//
	// true
	IncludeData *bool `json:"IncludeData,omitempty" xml:"IncludeData,omitempty"`
	// example:
	//
	// ["item_0","item_b"]
	ItemIds *string `json:"ItemIds,omitempty" xml:"ItemIds,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// op_9f1c2b3a4d5e6f708192a3b4c5d6e7f8
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s GetOperatorTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s GetOperatorTaskRequest) GoString() string {
	return s.String()
}

func (s *GetOperatorTaskRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *GetOperatorTaskRequest) GetIncludeData() *bool {
	return s.IncludeData
}

func (s *GetOperatorTaskRequest) GetItemIds() *string {
	return s.ItemIds
}

func (s *GetOperatorTaskRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *GetOperatorTaskRequest) SetDBClusterId(v string) *GetOperatorTaskRequest {
	s.DBClusterId = &v
	return s
}

func (s *GetOperatorTaskRequest) SetIncludeData(v bool) *GetOperatorTaskRequest {
	s.IncludeData = &v
	return s
}

func (s *GetOperatorTaskRequest) SetItemIds(v string) *GetOperatorTaskRequest {
	s.ItemIds = &v
	return s
}

func (s *GetOperatorTaskRequest) SetTaskId(v string) *GetOperatorTaskRequest {
	s.TaskId = &v
	return s
}

func (s *GetOperatorTaskRequest) Validate() error {
	return dara.Validate(s)
}

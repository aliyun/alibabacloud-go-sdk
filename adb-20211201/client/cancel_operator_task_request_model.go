// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelOperatorTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *CancelOperatorTaskRequest
	GetDBClusterId() *string
	SetItemIds(v string) *CancelOperatorTaskRequest
	GetItemIds() *string
	SetTaskId(v string) *CancelOperatorTaskRequest
	GetTaskId() *string
}

type CancelOperatorTaskRequest struct {
	// The ID of the database cluster, which is the AnalyticDB for MySQL Data Lakehouse Edition instance to which the online operator service belongs. It must be the same as the one used when the task was submitted.
	//
	// This parameter is required.
	//
	// example:
	//
	// am-bp19aaaaaa****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The JSON string of the array of item IDs to cancel. A maximum of 50 items are supported, and each ID must match the regular expression ^[a-zA-Z0-9_-]{1,64}$. If this parameter is omitted, all items of the task are canceled. If the array contains unknown IDs that do not belong to the task, the business error INVALID_ARGUMENT is returned and no cancellation is performed. Duplicate IDs are automatically deduplicated.
	//
	// example:
	//
	// ["item_0","item_b"]
	ItemIds *string `json:"ItemIds,omitempty" xml:"ItemIds,omitempty"`
	// The ID of the task. It must be 1 to 64 characters in length and is obtained from the Data.TaskId returned by InvokeOperator, in the format of op_ followed by a 32-character hexadecimal string. If the task does not exist, an HTTP 200 business error TASK_NOT_FOUND is returned.
	//
	// This parameter is required.
	//
	// example:
	//
	// op_9f1c2b3a4d5e6f708192a3b4c5d6e7f8
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s CancelOperatorTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s CancelOperatorTaskRequest) GoString() string {
	return s.String()
}

func (s *CancelOperatorTaskRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *CancelOperatorTaskRequest) GetItemIds() *string {
	return s.ItemIds
}

func (s *CancelOperatorTaskRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *CancelOperatorTaskRequest) SetDBClusterId(v string) *CancelOperatorTaskRequest {
	s.DBClusterId = &v
	return s
}

func (s *CancelOperatorTaskRequest) SetItemIds(v string) *CancelOperatorTaskRequest {
	s.ItemIds = &v
	return s
}

func (s *CancelOperatorTaskRequest) SetTaskId(v string) *CancelOperatorTaskRequest {
	s.TaskId = &v
	return s
}

func (s *CancelOperatorTaskRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOnsDLQMessagePageQueryByGroupIdRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBeginTime(v int64) *OnsDLQMessagePageQueryByGroupIdRequest
	GetBeginTime() *int64
	SetCurrentPage(v int32) *OnsDLQMessagePageQueryByGroupIdRequest
	GetCurrentPage() *int32
	SetEndTime(v int64) *OnsDLQMessagePageQueryByGroupIdRequest
	GetEndTime() *int64
	SetGroupId(v string) *OnsDLQMessagePageQueryByGroupIdRequest
	GetGroupId() *string
	SetInstanceId(v string) *OnsDLQMessagePageQueryByGroupIdRequest
	GetInstanceId() *string
	SetPageSize(v int32) *OnsDLQMessagePageQueryByGroupIdRequest
	GetPageSize() *int32
	SetTaskId(v string) *OnsDLQMessagePageQueryByGroupIdRequest
	GetTaskId() *string
}

type OnsDLQMessagePageQueryByGroupIdRequest struct {
	// The start timestamp of the query range. Unit: milliseconds.
	//
	// When you retrieve subsequent messages by using **TaskId**, the value of this parameter does not take effect. The start time specified in the first query is used by default.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1570723200000
	BeginTime *int64 `json:"BeginTime,omitempty" xml:"BeginTime,omitempty"`
	// The current page number of messages to retrieve. The value starts from 1 and increments. The maximum value is 50. The page number cannot exceed the maximum number of pages when you retrieve messages.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The end timestamp of the query range. Unit: milliseconds.
	//
	// When you retrieve subsequent messages by using **TaskId**, the value of this parameter does not take effect. The end time specified in the first query is used by default.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1570809600000
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The ID of the consumer group to be queried.
	//
	// This parameter is required.
	//
	// example:
	//
	// GID_test_group_id
	GroupId *string `json:"GroupId,omitempty" xml:"GroupId,omitempty"`
	// The instance ID corresponding to the messages to be queried.
	//
	// example:
	//
	// MQ_INST_111111111111_DOxxxxxx
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The maximum number of messages to display per page during paging. Default value: 20. Minimum value: 5. Maximum value: 50.
	//
	// When you retrieve subsequent messages by using **TaskId**, the settings of this parameter do not take effect. The number of messages per page specified in the first query is used by default.
	//
	// example:
	//
	// 5
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the query task. This parameter is not required for the first query but is required for retrieving subsequent messages. You can obtain this field from the result of the previous query.
	//
	// example:
	//
	// 0BC1310300002A9F000021E4D7A48346
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s OnsDLQMessagePageQueryByGroupIdRequest) String() string {
	return dara.Prettify(s)
}

func (s OnsDLQMessagePageQueryByGroupIdRequest) GoString() string {
	return s.String()
}

func (s *OnsDLQMessagePageQueryByGroupIdRequest) GetBeginTime() *int64 {
	return s.BeginTime
}

func (s *OnsDLQMessagePageQueryByGroupIdRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *OnsDLQMessagePageQueryByGroupIdRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *OnsDLQMessagePageQueryByGroupIdRequest) GetGroupId() *string {
	return s.GroupId
}

func (s *OnsDLQMessagePageQueryByGroupIdRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *OnsDLQMessagePageQueryByGroupIdRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *OnsDLQMessagePageQueryByGroupIdRequest) GetTaskId() *string {
	return s.TaskId
}

func (s *OnsDLQMessagePageQueryByGroupIdRequest) SetBeginTime(v int64) *OnsDLQMessagePageQueryByGroupIdRequest {
	s.BeginTime = &v
	return s
}

func (s *OnsDLQMessagePageQueryByGroupIdRequest) SetCurrentPage(v int32) *OnsDLQMessagePageQueryByGroupIdRequest {
	s.CurrentPage = &v
	return s
}

func (s *OnsDLQMessagePageQueryByGroupIdRequest) SetEndTime(v int64) *OnsDLQMessagePageQueryByGroupIdRequest {
	s.EndTime = &v
	return s
}

func (s *OnsDLQMessagePageQueryByGroupIdRequest) SetGroupId(v string) *OnsDLQMessagePageQueryByGroupIdRequest {
	s.GroupId = &v
	return s
}

func (s *OnsDLQMessagePageQueryByGroupIdRequest) SetInstanceId(v string) *OnsDLQMessagePageQueryByGroupIdRequest {
	s.InstanceId = &v
	return s
}

func (s *OnsDLQMessagePageQueryByGroupIdRequest) SetPageSize(v int32) *OnsDLQMessagePageQueryByGroupIdRequest {
	s.PageSize = &v
	return s
}

func (s *OnsDLQMessagePageQueryByGroupIdRequest) SetTaskId(v string) *OnsDLQMessagePageQueryByGroupIdRequest {
	s.TaskId = &v
	return s
}

func (s *OnsDLQMessagePageQueryByGroupIdRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetProgressResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetProgressResponseBodyData) *GetProgressResponseBody
	GetData() *GetProgressResponseBodyData
	SetRequestId(v string) *GetProgressResponseBody
	GetRequestId() *string
}

type GetProgressResponseBody struct {
	// The paging query results.
	Data *GetProgressResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetProgressResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetProgressResponseBody) GoString() string {
	return s.String()
}

func (s *GetProgressResponseBody) GetData() *GetProgressResponseBodyData {
	return s.Data
}

func (s *GetProgressResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetProgressResponseBody) SetData(v *GetProgressResponseBodyData) *GetProgressResponseBody {
	s.Data = v
	return s
}

func (s *GetProgressResponseBody) SetRequestId(v string) *GetProgressResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetProgressResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetProgressResponseBodyData struct {
	// The list of migration progress for each data source.
	ObjectList []*GetProgressResponseBodyDataObjectList `json:"objectList,omitempty" xml:"objectList,omitempty" type:"Repeated"`
	// The current page number.
	//
	// example:
	//
	// 1
	PageNum *int32 `json:"pageNum,omitempty" xml:"pageNum,omitempty"`
	// The number of data sources returned on the current page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
	// The total number of data sources that meet the query conditions.
	//
	// example:
	//
	// 2
	Total *int32 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s GetProgressResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetProgressResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetProgressResponseBodyData) GetObjectList() []*GetProgressResponseBodyDataObjectList {
	return s.ObjectList
}

func (s *GetProgressResponseBodyData) GetPageNum() *int32 {
	return s.PageNum
}

func (s *GetProgressResponseBodyData) GetPageSize() *int32 {
	return s.PageSize
}

func (s *GetProgressResponseBodyData) GetTotal() *int32 {
	return s.Total
}

func (s *GetProgressResponseBodyData) SetObjectList(v []*GetProgressResponseBodyDataObjectList) *GetProgressResponseBodyData {
	s.ObjectList = v
	return s
}

func (s *GetProgressResponseBodyData) SetPageNum(v int32) *GetProgressResponseBodyData {
	s.PageNum = &v
	return s
}

func (s *GetProgressResponseBodyData) SetPageSize(v int32) *GetProgressResponseBodyData {
	s.PageSize = &v
	return s
}

func (s *GetProgressResponseBodyData) SetTotal(v int32) *GetProgressResponseBodyData {
	s.Total = &v
	return s
}

func (s *GetProgressResponseBodyData) Validate() error {
	if s.ObjectList != nil {
		for _, item := range s.ObjectList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetProgressResponseBodyDataObjectList struct {
	// The number of migrated partitions.
	//
	// example:
	//
	// 80
	PartitionDone *int64 `json:"partitionDone,omitempty" xml:"partitionDone,omitempty"`
	// The number of partitions pending migration.
	//
	// example:
	//
	// 20
	PartitionTodo *int64 `json:"partitionTodo,omitempty" xml:"partitionTodo,omitempty"`
	// The amount of migrated data, in bytes.
	//
	// example:
	//
	// 1073741824
	SizeDone *int64 `json:"sizeDone,omitempty" xml:"sizeDone,omitempty"`
	// The amount of data pending migration, in bytes.
	//
	// example:
	//
	// 536870912
	SizeTodo *int64 `json:"sizeTodo,omitempty" xml:"sizeTodo,omitempty"`
	// The ID of the data source.
	//
	// example:
	//
	// 123
	SourceId *int64 `json:"sourceId,omitempty" xml:"sourceId,omitempty"`
	// The name of the data source.
	//
	// example:
	//
	// source_demo
	SourceName *string `json:"sourceName,omitempty" xml:"sourceName,omitempty"`
	// The number of running migration tasks.
	//
	// example:
	//
	// 1
	TaskDoing *int64 `json:"taskDoing,omitempty" xml:"taskDoing,omitempty"`
	// The number of completed migration tasks.
	//
	// example:
	//
	// 20
	TaskDone *int64 `json:"taskDone,omitempty" xml:"taskDone,omitempty"`
	// The number of pending or failed migration tasks.
	//
	// example:
	//
	// 4
	TaskTodo *int64 `json:"taskTodo,omitempty" xml:"taskTodo,omitempty"`
}

func (s GetProgressResponseBodyDataObjectList) String() string {
	return dara.Prettify(s)
}

func (s GetProgressResponseBodyDataObjectList) GoString() string {
	return s.String()
}

func (s *GetProgressResponseBodyDataObjectList) GetPartitionDone() *int64 {
	return s.PartitionDone
}

func (s *GetProgressResponseBodyDataObjectList) GetPartitionTodo() *int64 {
	return s.PartitionTodo
}

func (s *GetProgressResponseBodyDataObjectList) GetSizeDone() *int64 {
	return s.SizeDone
}

func (s *GetProgressResponseBodyDataObjectList) GetSizeTodo() *int64 {
	return s.SizeTodo
}

func (s *GetProgressResponseBodyDataObjectList) GetSourceId() *int64 {
	return s.SourceId
}

func (s *GetProgressResponseBodyDataObjectList) GetSourceName() *string {
	return s.SourceName
}

func (s *GetProgressResponseBodyDataObjectList) GetTaskDoing() *int64 {
	return s.TaskDoing
}

func (s *GetProgressResponseBodyDataObjectList) GetTaskDone() *int64 {
	return s.TaskDone
}

func (s *GetProgressResponseBodyDataObjectList) GetTaskTodo() *int64 {
	return s.TaskTodo
}

func (s *GetProgressResponseBodyDataObjectList) SetPartitionDone(v int64) *GetProgressResponseBodyDataObjectList {
	s.PartitionDone = &v
	return s
}

func (s *GetProgressResponseBodyDataObjectList) SetPartitionTodo(v int64) *GetProgressResponseBodyDataObjectList {
	s.PartitionTodo = &v
	return s
}

func (s *GetProgressResponseBodyDataObjectList) SetSizeDone(v int64) *GetProgressResponseBodyDataObjectList {
	s.SizeDone = &v
	return s
}

func (s *GetProgressResponseBodyDataObjectList) SetSizeTodo(v int64) *GetProgressResponseBodyDataObjectList {
	s.SizeTodo = &v
	return s
}

func (s *GetProgressResponseBodyDataObjectList) SetSourceId(v int64) *GetProgressResponseBodyDataObjectList {
	s.SourceId = &v
	return s
}

func (s *GetProgressResponseBodyDataObjectList) SetSourceName(v string) *GetProgressResponseBodyDataObjectList {
	s.SourceName = &v
	return s
}

func (s *GetProgressResponseBodyDataObjectList) SetTaskDoing(v int64) *GetProgressResponseBodyDataObjectList {
	s.TaskDoing = &v
	return s
}

func (s *GetProgressResponseBodyDataObjectList) SetTaskDone(v int64) *GetProgressResponseBodyDataObjectList {
	s.TaskDone = &v
	return s
}

func (s *GetProgressResponseBodyDataObjectList) SetTaskTodo(v int64) *GetProgressResponseBodyDataObjectList {
	s.TaskTodo = &v
	return s
}

func (s *GetProgressResponseBodyDataObjectList) Validate() error {
	return dara.Validate(s)
}

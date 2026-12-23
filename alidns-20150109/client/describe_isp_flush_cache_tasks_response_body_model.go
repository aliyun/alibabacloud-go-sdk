// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeIspFlushCacheTasksResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetIspFlushCacheTasks(v []*DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks) *DescribeIspFlushCacheTasksResponseBody
	GetIspFlushCacheTasks() []*DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks
	SetPageNumber(v int32) *DescribeIspFlushCacheTasksResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeIspFlushCacheTasksResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeIspFlushCacheTasksResponseBody
	GetRequestId() *string
	SetTotalItems(v int32) *DescribeIspFlushCacheTasksResponseBody
	GetTotalItems() *int32
	SetTotalPages(v int32) *DescribeIspFlushCacheTasksResponseBody
	GetTotalPages() *int32
}

type DescribeIspFlushCacheTasksResponseBody struct {
	// The list of cache refresh tasks that match the query conditions.
	IspFlushCacheTasks []*DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks `json:"IspFlushCacheTasks,omitempty" xml:"IspFlushCacheTasks,omitempty" type:"Repeated"`
	// The current page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries returned per page.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The unique ID of the request.
	//
	// example:
	//
	// 536E9CAD-DB30-4647-AC87-AA5CC38C5382
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries that match the query conditions.
	//
	// example:
	//
	// 1
	TotalItems *int32 `json:"TotalItems,omitempty" xml:"TotalItems,omitempty"`
	// The total number of pages that match the query conditions.
	//
	// example:
	//
	// 1
	TotalPages *int32 `json:"TotalPages,omitempty" xml:"TotalPages,omitempty"`
}

func (s DescribeIspFlushCacheTasksResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeIspFlushCacheTasksResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeIspFlushCacheTasksResponseBody) GetIspFlushCacheTasks() []*DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks {
	return s.IspFlushCacheTasks
}

func (s *DescribeIspFlushCacheTasksResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeIspFlushCacheTasksResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeIspFlushCacheTasksResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeIspFlushCacheTasksResponseBody) GetTotalItems() *int32 {
	return s.TotalItems
}

func (s *DescribeIspFlushCacheTasksResponseBody) GetTotalPages() *int32 {
	return s.TotalPages
}

func (s *DescribeIspFlushCacheTasksResponseBody) SetIspFlushCacheTasks(v []*DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks) *DescribeIspFlushCacheTasksResponseBody {
	s.IspFlushCacheTasks = v
	return s
}

func (s *DescribeIspFlushCacheTasksResponseBody) SetPageNumber(v int32) *DescribeIspFlushCacheTasksResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeIspFlushCacheTasksResponseBody) SetPageSize(v int32) *DescribeIspFlushCacheTasksResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeIspFlushCacheTasksResponseBody) SetRequestId(v string) *DescribeIspFlushCacheTasksResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeIspFlushCacheTasksResponseBody) SetTotalItems(v int32) *DescribeIspFlushCacheTasksResponseBody {
	s.TotalItems = &v
	return s
}

func (s *DescribeIspFlushCacheTasksResponseBody) SetTotalPages(v int32) *DescribeIspFlushCacheTasksResponseBody {
	s.TotalPages = &v
	return s
}

func (s *DescribeIspFlushCacheTasksResponseBody) Validate() error {
	if s.IspFlushCacheTasks != nil {
		for _, item := range s.IspFlushCacheTasks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks struct {
	// The time when the task was created. The time is displayed in UTC in the yyyy-MM-ddTHH:mmZ format.
	//
	// example:
	//
	// 2024-06-14T00:00Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The timestamp when the task was created, in milliseconds.
	//
	// example:
	//
	// 1718323200000
	CreateTimestamp *int64 `json:"CreateTimestamp,omitempty" xml:"CreateTimestamp,omitempty"`
	// The domain name that is refreshed by the task.
	//
	// example:
	//
	// example.com
	DomainName *string `json:"DomainName,omitempty" xml:"DomainName,omitempty"`
	// The ID of the cache refresh instance to which the task belongs.
	//
	// example:
	//
	// instance-123
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
	// The name of the cache refresh instance to which the task belongs.
	//
	// example:
	//
	// updated-name
	InstanceName *string `json:"InstanceName,omitempty" xml:"InstanceName,omitempty"`
	// The ISP refreshed by the task. A value of TELECOM indicates China Telecom.
	//
	// example:
	//
	// TELECOM
	Isp *string `json:"Isp,omitempty" xml:"Isp,omitempty"`
	// The ID of the cache refresh task.
	//
	// example:
	//
	// 123
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The status of the task. Valid values: EXECUTING, SUCCESSFUL, and FAILED.
	//
	// example:
	//
	// EXECUTING
	TaskStatus *string `json:"TaskStatus,omitempty" xml:"TaskStatus,omitempty"`
}

func (s DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks) String() string {
	return dara.Prettify(s)
}

func (s DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks) GoString() string {
	return s.String()
}

func (s *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks) GetCreateTime() *string {
	return s.CreateTime
}

func (s *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks) GetCreateTimestamp() *int64 {
	return s.CreateTimestamp
}

func (s *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks) GetDomainName() *string {
	return s.DomainName
}

func (s *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks) GetInstanceName() *string {
	return s.InstanceName
}

func (s *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks) GetIsp() *string {
	return s.Isp
}

func (s *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks) GetTaskId() *string {
	return s.TaskId
}

func (s *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks) GetTaskStatus() *string {
	return s.TaskStatus
}

func (s *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks) SetCreateTime(v string) *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks {
	s.CreateTime = &v
	return s
}

func (s *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks) SetCreateTimestamp(v int64) *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks {
	s.CreateTimestamp = &v
	return s
}

func (s *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks) SetDomainName(v string) *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks {
	s.DomainName = &v
	return s
}

func (s *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks) SetInstanceId(v string) *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks {
	s.InstanceId = &v
	return s
}

func (s *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks) SetInstanceName(v string) *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks {
	s.InstanceName = &v
	return s
}

func (s *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks) SetIsp(v string) *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks {
	s.Isp = &v
	return s
}

func (s *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks) SetTaskId(v string) *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks {
	s.TaskId = &v
	return s
}

func (s *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks) SetTaskStatus(v string) *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks {
	s.TaskStatus = &v
	return s
}

func (s *DescribeIspFlushCacheTasksResponseBodyIspFlushCacheTasks) Validate() error {
	return dara.Validate(s)
}

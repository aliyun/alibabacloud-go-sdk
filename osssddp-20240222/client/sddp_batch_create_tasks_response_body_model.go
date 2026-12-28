// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpBatchCreateTasksResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetFailedCount(v int32) *SddpBatchCreateTasksResponseBody
	GetFailedCount() *int32
	SetItems(v []*SddpBatchCreateTasksResponseBodyItems) *SddpBatchCreateTasksResponseBody
	GetItems() []*SddpBatchCreateTasksResponseBodyItems
	SetRequestId(v string) *SddpBatchCreateTasksResponseBody
	GetRequestId() *string
	SetSuccessCount(v int32) *SddpBatchCreateTasksResponseBody
	GetSuccessCount() *int32
}

type SddpBatchCreateTasksResponseBody struct {
	// The number of buckets for which task creation failed.
	//
	// example:
	//
	// 1
	FailedCount *int32 `json:"FailedCount,omitempty" xml:"FailedCount,omitempty"`
	// The processing results of each bucket, returned in the same order as the input in BucketList.
	Items []*SddpBatchCreateTasksResponseBodyItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// The unique identifier of the request, which can be used to query the call history.
	//
	// example:
	//
	// 7C1D2A98-8B6C-4213-9139-861EDF84EE39
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The number of buckets that were successfully processed, including buckets for which an existing task ID is returned.
	//
	// example:
	//
	// 1
	SuccessCount *int32 `json:"SuccessCount,omitempty" xml:"SuccessCount,omitempty"`
}

func (s SddpBatchCreateTasksResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SddpBatchCreateTasksResponseBody) GoString() string {
	return s.String()
}

func (s *SddpBatchCreateTasksResponseBody) GetFailedCount() *int32 {
	return s.FailedCount
}

func (s *SddpBatchCreateTasksResponseBody) GetItems() []*SddpBatchCreateTasksResponseBodyItems {
	return s.Items
}

func (s *SddpBatchCreateTasksResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SddpBatchCreateTasksResponseBody) GetSuccessCount() *int32 {
	return s.SuccessCount
}

func (s *SddpBatchCreateTasksResponseBody) SetFailedCount(v int32) *SddpBatchCreateTasksResponseBody {
	s.FailedCount = &v
	return s
}

func (s *SddpBatchCreateTasksResponseBody) SetItems(v []*SddpBatchCreateTasksResponseBodyItems) *SddpBatchCreateTasksResponseBody {
	s.Items = v
	return s
}

func (s *SddpBatchCreateTasksResponseBody) SetRequestId(v string) *SddpBatchCreateTasksResponseBody {
	s.RequestId = &v
	return s
}

func (s *SddpBatchCreateTasksResponseBody) SetSuccessCount(v int32) *SddpBatchCreateTasksResponseBody {
	s.SuccessCount = &v
	return s
}

func (s *SddpBatchCreateTasksResponseBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type SddpBatchCreateTasksResponseBodyItems struct {
	// The name of the OSS bucket.
	//
	// example:
	//
	// example-archive
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The error code returned when the bucket fails to be processed.
	//
	// example:
	//
	// oss_task_create_failed
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The error message returned when the bucket fails to be processed.
	//
	// example:
	//
	// The OSS task could not be created. Please retry.
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// Indicates whether the bucket was successfully processed. A value of true indicates that a task ID is returned. A value of false indicates that the processing failed.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The task ID returned when the processing is successful. You can use it to query or manage the task for the bucket.
	//
	// example:
	//
	// 452801
	TaskId *int64 `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
}

func (s SddpBatchCreateTasksResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s SddpBatchCreateTasksResponseBodyItems) GoString() string {
	return s.String()
}

func (s *SddpBatchCreateTasksResponseBodyItems) GetBucketName() *string {
	return s.BucketName
}

func (s *SddpBatchCreateTasksResponseBodyItems) GetCode() *string {
	return s.Code
}

func (s *SddpBatchCreateTasksResponseBodyItems) GetMessage() *string {
	return s.Message
}

func (s *SddpBatchCreateTasksResponseBodyItems) GetSuccess() *bool {
	return s.Success
}

func (s *SddpBatchCreateTasksResponseBodyItems) GetTaskId() *int64 {
	return s.TaskId
}

func (s *SddpBatchCreateTasksResponseBodyItems) SetBucketName(v string) *SddpBatchCreateTasksResponseBodyItems {
	s.BucketName = &v
	return s
}

func (s *SddpBatchCreateTasksResponseBodyItems) SetCode(v string) *SddpBatchCreateTasksResponseBodyItems {
	s.Code = &v
	return s
}

func (s *SddpBatchCreateTasksResponseBodyItems) SetMessage(v string) *SddpBatchCreateTasksResponseBodyItems {
	s.Message = &v
	return s
}

func (s *SddpBatchCreateTasksResponseBodyItems) SetSuccess(v bool) *SddpBatchCreateTasksResponseBodyItems {
	s.Success = &v
	return s
}

func (s *SddpBatchCreateTasksResponseBodyItems) SetTaskId(v int64) *SddpBatchCreateTasksResponseBodyItems {
	s.TaskId = &v
	return s
}

func (s *SddpBatchCreateTasksResponseBodyItems) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTargetByBatchRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBatchId(v int64) *ListTargetByBatchRequest
	GetBatchId() *int64
	SetCurrentPage(v int32) *ListTargetByBatchRequest
	GetCurrentPage() *int32
	SetOperationBase(v int32) *ListTargetByBatchRequest
	GetOperationBase() *int32
	SetPageSize(v int32) *ListTargetByBatchRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *ListTargetByBatchRequest
	GetResourceDirectoryAccountId() *int64
}

type ListTargetByBatchRequest struct {
	// The release batch ID.
	//
	// This parameter is required. If this parameter is not provided, the service returns a 503 ServiceUnavailable error.
	//
	// example:
	//
	// 1371
	BatchId *int64 `json:"BatchId,omitempty" xml:"BatchId,omitempty"`
	// The current page number for paging in a paged query.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The asset selection dimension. Valid values:
	//
	// - **0**: Server instance
	//
	// - **1**: Server group
	//
	// - **2**: VPC-connected instance ID
	//
	// example:
	//
	// 0
	OperationBase *int32 `json:"OperationBase,omitempty" xml:"OperationBase,omitempty"`
	// The maximum number of entries per page for paging in a paged query.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts in the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
}

func (s ListTargetByBatchRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTargetByBatchRequest) GoString() string {
	return s.String()
}

func (s *ListTargetByBatchRequest) GetBatchId() *int64 {
	return s.BatchId
}

func (s *ListTargetByBatchRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListTargetByBatchRequest) GetOperationBase() *int32 {
	return s.OperationBase
}

func (s *ListTargetByBatchRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListTargetByBatchRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListTargetByBatchRequest) SetBatchId(v int64) *ListTargetByBatchRequest {
	s.BatchId = &v
	return s
}

func (s *ListTargetByBatchRequest) SetCurrentPage(v int32) *ListTargetByBatchRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListTargetByBatchRequest) SetOperationBase(v int32) *ListTargetByBatchRequest {
	s.OperationBase = &v
	return s
}

func (s *ListTargetByBatchRequest) SetPageSize(v int32) *ListTargetByBatchRequest {
	s.PageSize = &v
	return s
}

func (s *ListTargetByBatchRequest) SetResourceDirectoryAccountId(v int64) *ListTargetByBatchRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListTargetByBatchRequest) Validate() error {
	return dara.Validate(s)
}

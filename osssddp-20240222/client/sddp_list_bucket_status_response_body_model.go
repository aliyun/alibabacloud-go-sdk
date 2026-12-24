// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpListBucketStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *SddpListBucketStatusResponseBody
	GetCurrentPage() *int32
	SetItems(v []*SddpListBucketStatusResponseBodyItems) *SddpListBucketStatusResponseBody
	GetItems() []*SddpListBucketStatusResponseBodyItems
	SetPageSize(v int32) *SddpListBucketStatusResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *SddpListBucketStatusResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *SddpListBucketStatusResponseBody
	GetTotalCount() *int32
}

type SddpListBucketStatusResponseBody struct {
	// The current page number returned.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The list of buckets that meet the filtering conditions for region, name, and authorization status.
	Items []*SddpListBucketStatusResponseBodyItems `json:"Items,omitempty" xml:"Items,omitempty" type:"Repeated"`
	// The number of records per page used for the current pagination.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The unique identifier of the request, which can be used to query call records.
	//
	// example:
	//
	// 7C1D2A98-8B6C-4213-9139-861EDF84EE39
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of records that meet the current query conditions.
	//
	// example:
	//
	// 12
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s SddpListBucketStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SddpListBucketStatusResponseBody) GoString() string {
	return s.String()
}

func (s *SddpListBucketStatusResponseBody) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *SddpListBucketStatusResponseBody) GetItems() []*SddpListBucketStatusResponseBodyItems {
	return s.Items
}

func (s *SddpListBucketStatusResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *SddpListBucketStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SddpListBucketStatusResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *SddpListBucketStatusResponseBody) SetCurrentPage(v int32) *SddpListBucketStatusResponseBody {
	s.CurrentPage = &v
	return s
}

func (s *SddpListBucketStatusResponseBody) SetItems(v []*SddpListBucketStatusResponseBodyItems) *SddpListBucketStatusResponseBody {
	s.Items = v
	return s
}

func (s *SddpListBucketStatusResponseBody) SetPageSize(v int32) *SddpListBucketStatusResponseBody {
	s.PageSize = &v
	return s
}

func (s *SddpListBucketStatusResponseBody) SetRequestId(v string) *SddpListBucketStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *SddpListBucketStatusResponseBody) SetTotalCount(v int32) *SddpListBucketStatusResponseBody {
	s.TotalCount = &v
	return s
}

func (s *SddpListBucketStatusResponseBody) Validate() error {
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

type SddpListBucketStatusResponseBodyItems struct {
	// The Data Security Center authorization status of the bucket. A value of `1` indicates that a recognition task is created, and the authorization is retained even if the task is paused. A value of `0` indicates that no recognition task is created.
	//
	// example:
	//
	// 1
	AuthStatus *int32 `json:"AuthStatus,omitempty" xml:"AuthStatus,omitempty"`
	// The name of the OSS bucket.
	//
	// example:
	//
	// example-archive
	BucketName *string `json:"BucketName,omitempty" xml:"BucketName,omitempty"`
	// The ID of the OSS region.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The capacity of the synchronized bucket, in bytes. This parameter is empty if the capacity has not been synchronized.
	//
	// example:
	//
	// 1048576
	StorageSize *int64 `json:"StorageSize,omitempty" xml:"StorageSize,omitempty"`
}

func (s SddpListBucketStatusResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s SddpListBucketStatusResponseBodyItems) GoString() string {
	return s.String()
}

func (s *SddpListBucketStatusResponseBodyItems) GetAuthStatus() *int32 {
	return s.AuthStatus
}

func (s *SddpListBucketStatusResponseBodyItems) GetBucketName() *string {
	return s.BucketName
}

func (s *SddpListBucketStatusResponseBodyItems) GetRegionId() *string {
	return s.RegionId
}

func (s *SddpListBucketStatusResponseBodyItems) GetStorageSize() *int64 {
	return s.StorageSize
}

func (s *SddpListBucketStatusResponseBodyItems) SetAuthStatus(v int32) *SddpListBucketStatusResponseBodyItems {
	s.AuthStatus = &v
	return s
}

func (s *SddpListBucketStatusResponseBodyItems) SetBucketName(v string) *SddpListBucketStatusResponseBodyItems {
	s.BucketName = &v
	return s
}

func (s *SddpListBucketStatusResponseBodyItems) SetRegionId(v string) *SddpListBucketStatusResponseBodyItems {
	s.RegionId = &v
	return s
}

func (s *SddpListBucketStatusResponseBodyItems) SetStorageSize(v int64) *SddpListBucketStatusResponseBodyItems {
	s.StorageSize = &v
	return s
}

func (s *SddpListBucketStatusResponseBodyItems) Validate() error {
	return dara.Validate(s)
}

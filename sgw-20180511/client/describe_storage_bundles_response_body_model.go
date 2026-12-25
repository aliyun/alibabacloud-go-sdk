// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeStorageBundlesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeStorageBundlesResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeStorageBundlesResponseBody
	GetMessage() *string
	SetPageNumber(v int32) *DescribeStorageBundlesResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeStorageBundlesResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeStorageBundlesResponseBody
	GetRequestId() *string
	SetStorageBundles(v *DescribeStorageBundlesResponseBodyStorageBundles) *DescribeStorageBundlesResponseBody
	GetStorageBundles() *DescribeStorageBundlesResponseBodyStorageBundles
	SetSuccess(v bool) *DescribeStorageBundlesResponseBody
	GetSuccess() *bool
	SetTotalCount(v int32) *DescribeStorageBundlesResponseBody
	GetTotalCount() *int32
}

type DescribeStorageBundlesResponseBody struct {
	// The status code. A status code of 200 indicates that the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The description of the request result.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The page number of the gateway cluster list.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries returned on each page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 1EB4639B-0812-4F2D-AB78-194E67645E357
	RequestId      *string                                           `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	StorageBundles *DescribeStorageBundlesResponseBodyStorageBundles `json:"StorageBundles,omitempty" xml:"StorageBundles,omitempty" type:"Struct"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of gateway clusters.
	//
	// example:
	//
	// 20
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeStorageBundlesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeStorageBundlesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeStorageBundlesResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeStorageBundlesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeStorageBundlesResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeStorageBundlesResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeStorageBundlesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeStorageBundlesResponseBody) GetStorageBundles() *DescribeStorageBundlesResponseBodyStorageBundles {
	return s.StorageBundles
}

func (s *DescribeStorageBundlesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeStorageBundlesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeStorageBundlesResponseBody) SetCode(v string) *DescribeStorageBundlesResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeStorageBundlesResponseBody) SetMessage(v string) *DescribeStorageBundlesResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeStorageBundlesResponseBody) SetPageNumber(v int32) *DescribeStorageBundlesResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeStorageBundlesResponseBody) SetPageSize(v int32) *DescribeStorageBundlesResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeStorageBundlesResponseBody) SetRequestId(v string) *DescribeStorageBundlesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeStorageBundlesResponseBody) SetStorageBundles(v *DescribeStorageBundlesResponseBodyStorageBundles) *DescribeStorageBundlesResponseBody {
	s.StorageBundles = v
	return s
}

func (s *DescribeStorageBundlesResponseBody) SetSuccess(v bool) *DescribeStorageBundlesResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeStorageBundlesResponseBody) SetTotalCount(v int32) *DescribeStorageBundlesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeStorageBundlesResponseBody) Validate() error {
	if s.StorageBundles != nil {
		if err := s.StorageBundles.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeStorageBundlesResponseBodyStorageBundles struct {
	StorageBundle []*DescribeStorageBundlesResponseBodyStorageBundlesStorageBundle `json:"StorageBundle,omitempty" xml:"StorageBundle,omitempty" type:"Repeated"`
}

func (s DescribeStorageBundlesResponseBodyStorageBundles) String() string {
	return dara.Prettify(s)
}

func (s DescribeStorageBundlesResponseBodyStorageBundles) GoString() string {
	return s.String()
}

func (s *DescribeStorageBundlesResponseBodyStorageBundles) GetStorageBundle() []*DescribeStorageBundlesResponseBodyStorageBundlesStorageBundle {
	return s.StorageBundle
}

func (s *DescribeStorageBundlesResponseBodyStorageBundles) SetStorageBundle(v []*DescribeStorageBundlesResponseBodyStorageBundlesStorageBundle) *DescribeStorageBundlesResponseBodyStorageBundles {
	s.StorageBundle = v
	return s
}

func (s *DescribeStorageBundlesResponseBodyStorageBundles) Validate() error {
	if s.StorageBundle != nil {
		for _, item := range s.StorageBundle {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeStorageBundlesResponseBodyStorageBundlesStorageBundle struct {
	BackendBucketRegionId *string `json:"BackendBucketRegionId,omitempty" xml:"BackendBucketRegionId,omitempty"`
	CreatedTime           *int64  `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	Description           *string `json:"Description,omitempty" xml:"Description,omitempty"`
	Name                  *string `json:"Name,omitempty" xml:"Name,omitempty"`
	StorageBundleId       *string `json:"StorageBundleId,omitempty" xml:"StorageBundleId,omitempty"`
}

func (s DescribeStorageBundlesResponseBodyStorageBundlesStorageBundle) String() string {
	return dara.Prettify(s)
}

func (s DescribeStorageBundlesResponseBodyStorageBundlesStorageBundle) GoString() string {
	return s.String()
}

func (s *DescribeStorageBundlesResponseBodyStorageBundlesStorageBundle) GetBackendBucketRegionId() *string {
	return s.BackendBucketRegionId
}

func (s *DescribeStorageBundlesResponseBodyStorageBundlesStorageBundle) GetCreatedTime() *int64 {
	return s.CreatedTime
}

func (s *DescribeStorageBundlesResponseBodyStorageBundlesStorageBundle) GetDescription() *string {
	return s.Description
}

func (s *DescribeStorageBundlesResponseBodyStorageBundlesStorageBundle) GetName() *string {
	return s.Name
}

func (s *DescribeStorageBundlesResponseBodyStorageBundlesStorageBundle) GetStorageBundleId() *string {
	return s.StorageBundleId
}

func (s *DescribeStorageBundlesResponseBodyStorageBundlesStorageBundle) SetBackendBucketRegionId(v string) *DescribeStorageBundlesResponseBodyStorageBundlesStorageBundle {
	s.BackendBucketRegionId = &v
	return s
}

func (s *DescribeStorageBundlesResponseBodyStorageBundlesStorageBundle) SetCreatedTime(v int64) *DescribeStorageBundlesResponseBodyStorageBundlesStorageBundle {
	s.CreatedTime = &v
	return s
}

func (s *DescribeStorageBundlesResponseBodyStorageBundlesStorageBundle) SetDescription(v string) *DescribeStorageBundlesResponseBodyStorageBundlesStorageBundle {
	s.Description = &v
	return s
}

func (s *DescribeStorageBundlesResponseBodyStorageBundlesStorageBundle) SetName(v string) *DescribeStorageBundlesResponseBodyStorageBundlesStorageBundle {
	s.Name = &v
	return s
}

func (s *DescribeStorageBundlesResponseBodyStorageBundlesStorageBundle) SetStorageBundleId(v string) *DescribeStorageBundlesResponseBodyStorageBundlesStorageBundle {
	s.StorageBundleId = &v
	return s
}

func (s *DescribeStorageBundlesResponseBodyStorageBundlesStorageBundle) Validate() error {
	return dara.Validate(s)
}

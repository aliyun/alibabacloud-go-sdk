// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeStorageBundleResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetBackendBucketRegionId(v string) *DescribeStorageBundleResponseBody
	GetBackendBucketRegionId() *string
	SetCode(v string) *DescribeStorageBundleResponseBody
	GetCode() *string
	SetCreatedTime(v int64) *DescribeStorageBundleResponseBody
	GetCreatedTime() *int64
	SetDescription(v string) *DescribeStorageBundleResponseBody
	GetDescription() *string
	SetMessage(v string) *DescribeStorageBundleResponseBody
	GetMessage() *string
	SetName(v string) *DescribeStorageBundleResponseBody
	GetName() *string
	SetRequestId(v string) *DescribeStorageBundleResponseBody
	GetRequestId() *string
	SetStorageBundleId(v string) *DescribeStorageBundleResponseBody
	GetStorageBundleId() *string
	SetSuccess(v bool) *DescribeStorageBundleResponseBody
	GetSuccess() *bool
}

type DescribeStorageBundleResponseBody struct {
	// The region where the gateway cluster is located.
	//
	// example:
	//
	// cn-shanghai
	BackendBucketRegionId *string `json:"BackendBucketRegionId,omitempty" xml:"BackendBucketRegionId,omitempty"`
	// The status code. A status code of 200 indicates that the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The UNIX timestamp when the gateway cluster was created. Unit: seconds.
	//
	// example:
	//
	// 1657706998
	CreatedTime *int64 `json:"CreatedTime,omitempty" xml:"CreatedTime,omitempty"`
	// The description of the gateway cluster.
	//
	// example:
	//
	// Test cluster
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The message that is returned.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The name of the gateway cluster.
	//
	// example:
	//
	// sdfa***
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 736C7733-FCED-4AFB-8407-C325F210CE03
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The ID of the gateway cluster.
	//
	// example:
	//
	// sb-000dt67z4ijqfocpy***
	StorageBundleId *string `json:"StorageBundleId,omitempty" xml:"StorageBundleId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeStorageBundleResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeStorageBundleResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeStorageBundleResponseBody) GetBackendBucketRegionId() *string {
	return s.BackendBucketRegionId
}

func (s *DescribeStorageBundleResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeStorageBundleResponseBody) GetCreatedTime() *int64 {
	return s.CreatedTime
}

func (s *DescribeStorageBundleResponseBody) GetDescription() *string {
	return s.Description
}

func (s *DescribeStorageBundleResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeStorageBundleResponseBody) GetName() *string {
	return s.Name
}

func (s *DescribeStorageBundleResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeStorageBundleResponseBody) GetStorageBundleId() *string {
	return s.StorageBundleId
}

func (s *DescribeStorageBundleResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeStorageBundleResponseBody) SetBackendBucketRegionId(v string) *DescribeStorageBundleResponseBody {
	s.BackendBucketRegionId = &v
	return s
}

func (s *DescribeStorageBundleResponseBody) SetCode(v string) *DescribeStorageBundleResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeStorageBundleResponseBody) SetCreatedTime(v int64) *DescribeStorageBundleResponseBody {
	s.CreatedTime = &v
	return s
}

func (s *DescribeStorageBundleResponseBody) SetDescription(v string) *DescribeStorageBundleResponseBody {
	s.Description = &v
	return s
}

func (s *DescribeStorageBundleResponseBody) SetMessage(v string) *DescribeStorageBundleResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeStorageBundleResponseBody) SetName(v string) *DescribeStorageBundleResponseBody {
	s.Name = &v
	return s
}

func (s *DescribeStorageBundleResponseBody) SetRequestId(v string) *DescribeStorageBundleResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeStorageBundleResponseBody) SetStorageBundleId(v string) *DescribeStorageBundleResponseBody {
	s.StorageBundleId = &v
	return s
}

func (s *DescribeStorageBundleResponseBody) SetSuccess(v bool) *DescribeStorageBundleResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeStorageBundleResponseBody) Validate() error {
	return dara.Validate(s)
}

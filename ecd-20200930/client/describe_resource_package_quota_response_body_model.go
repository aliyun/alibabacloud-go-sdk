// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeResourcePackageQuotaResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DescribeResourcePackageQuotaResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *DescribeResourcePackageQuotaResponseBody
	GetTotalCount() *int32
	SetUsedCount(v int32) *DescribeResourcePackageQuotaResponseBody
	GetUsedCount() *int32
}

type DescribeResourcePackageQuotaResponseBody struct {
	// The ID of the request.
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total quota of resource plans.
	//
	// example:
	//
	// 10
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
	// The used quota of resource plans.
	//
	// example:
	//
	// 3
	UsedCount *int32 `json:"UsedCount,omitempty" xml:"UsedCount,omitempty"`
}

func (s DescribeResourcePackageQuotaResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeResourcePackageQuotaResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeResourcePackageQuotaResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeResourcePackageQuotaResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeResourcePackageQuotaResponseBody) GetUsedCount() *int32 {
	return s.UsedCount
}

func (s *DescribeResourcePackageQuotaResponseBody) SetRequestId(v string) *DescribeResourcePackageQuotaResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeResourcePackageQuotaResponseBody) SetTotalCount(v int32) *DescribeResourcePackageQuotaResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeResourcePackageQuotaResponseBody) SetUsedCount(v int32) *DescribeResourcePackageQuotaResponseBody {
	s.UsedCount = &v
	return s
}

func (s *DescribeResourcePackageQuotaResponseBody) Validate() error {
	return dara.Validate(s)
}

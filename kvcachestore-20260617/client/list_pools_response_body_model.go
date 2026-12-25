// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPoolsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListPoolsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListPoolsResponseBody
	GetNextToken() *string
	SetPageNumber(v int32) *ListPoolsResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListPoolsResponseBody
	GetPageSize() *int32
	SetPageTotal(v int32) *ListPoolsResponseBody
	GetPageTotal() *int32
	SetPools(v []*ListPoolsResponseBodyPools) *ListPoolsResponseBody
	GetPools() []*ListPoolsResponseBodyPools
	SetRequestId(v string) *ListPoolsResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListPoolsResponseBody
	GetTotalCount() *int32
}

type ListPoolsResponseBody struct {
	// The maximum number of entries returned for a single pagination request.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The cursor for the next page. This parameter is empty when no more data is available. This parameter is returned for cursor-based and default pagination, but is not returned when PageNumber and PageSize are explicitly specified.
	//
	// example:
	//
	// caeba0bbb2be03f84eb48b699f0a4883
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The current page number. This parameter is valid only when page number-based pagination is used.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. This parameter is valid only when page number-based pagination is used.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The total number of pages. This parameter is returned only when page number-based pagination is used.
	//
	// example:
	//
	// 1
	PageTotal *int32 `json:"PageTotal,omitempty" xml:"PageTotal,omitempty"`
	// The list of pools.
	Pools []*ListPoolsResponseBodyPools `json:"Pools,omitempty" xml:"Pools,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// request-id-xxx
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of pools. This parameter is returned only when page number-based pagination is used or no pagination parameters are specified. The value is -1 when cursor-based pagination is used.
	//
	// example:
	//
	// 10
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListPoolsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListPoolsResponseBody) GoString() string {
	return s.String()
}

func (s *ListPoolsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListPoolsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListPoolsResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListPoolsResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListPoolsResponseBody) GetPageTotal() *int32 {
	return s.PageTotal
}

func (s *ListPoolsResponseBody) GetPools() []*ListPoolsResponseBodyPools {
	return s.Pools
}

func (s *ListPoolsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListPoolsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListPoolsResponseBody) SetMaxResults(v int32) *ListPoolsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListPoolsResponseBody) SetNextToken(v string) *ListPoolsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListPoolsResponseBody) SetPageNumber(v int32) *ListPoolsResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListPoolsResponseBody) SetPageSize(v int32) *ListPoolsResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListPoolsResponseBody) SetPageTotal(v int32) *ListPoolsResponseBody {
	s.PageTotal = &v
	return s
}

func (s *ListPoolsResponseBody) SetPools(v []*ListPoolsResponseBodyPools) *ListPoolsResponseBody {
	s.Pools = v
	return s
}

func (s *ListPoolsResponseBody) SetRequestId(v string) *ListPoolsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListPoolsResponseBody) SetTotalCount(v int32) *ListPoolsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListPoolsResponseBody) Validate() error {
	if s.Pools != nil {
		for _, item := range s.Pools {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListPoolsResponseBodyPools struct {
	// The access endpoint, which is the user-side endpoint domain name. This parameter is returned only when the access link is active.
	//
	// example:
	//
	// ep-xxxxx.epsrv-xxxxx.cn-hangzhou.privatelink.aliyuncs.com
	AccessEndpoint *string `json:"AccessEndpoint,omitempty" xml:"AccessEndpoint,omitempty"`
	// The creation time in ISO 8601 format.
	//
	// example:
	//
	// 2026-06-18T10:00:00Z
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The pool description.
	//
	// example:
	//
	// production g3 pool
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The pool name.
	//
	// example:
	//
	// production-pool
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// Pool ID
	//
	// example:
	//
	// g3p-xxxxx
	PoolId *string `json:"PoolId,omitempty" xml:"PoolId,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The pool status. Valid values: Creating, Created, Stopping, Stopped, Resuming, and Deleting.
	//
	// example:
	//
	// Created
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The zone ID.
	//
	// example:
	//
	// cn-hangzhou-a
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s ListPoolsResponseBodyPools) String() string {
	return dara.Prettify(s)
}

func (s ListPoolsResponseBodyPools) GoString() string {
	return s.String()
}

func (s *ListPoolsResponseBodyPools) GetAccessEndpoint() *string {
	return s.AccessEndpoint
}

func (s *ListPoolsResponseBodyPools) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListPoolsResponseBodyPools) GetDescription() *string {
	return s.Description
}

func (s *ListPoolsResponseBodyPools) GetName() *string {
	return s.Name
}

func (s *ListPoolsResponseBodyPools) GetPoolId() *string {
	return s.PoolId
}

func (s *ListPoolsResponseBodyPools) GetRegionId() *string {
	return s.RegionId
}

func (s *ListPoolsResponseBodyPools) GetStatus() *string {
	return s.Status
}

func (s *ListPoolsResponseBodyPools) GetZoneId() *string {
	return s.ZoneId
}

func (s *ListPoolsResponseBodyPools) SetAccessEndpoint(v string) *ListPoolsResponseBodyPools {
	s.AccessEndpoint = &v
	return s
}

func (s *ListPoolsResponseBodyPools) SetCreateTime(v string) *ListPoolsResponseBodyPools {
	s.CreateTime = &v
	return s
}

func (s *ListPoolsResponseBodyPools) SetDescription(v string) *ListPoolsResponseBodyPools {
	s.Description = &v
	return s
}

func (s *ListPoolsResponseBodyPools) SetName(v string) *ListPoolsResponseBodyPools {
	s.Name = &v
	return s
}

func (s *ListPoolsResponseBodyPools) SetPoolId(v string) *ListPoolsResponseBodyPools {
	s.PoolId = &v
	return s
}

func (s *ListPoolsResponseBodyPools) SetRegionId(v string) *ListPoolsResponseBodyPools {
	s.RegionId = &v
	return s
}

func (s *ListPoolsResponseBodyPools) SetStatus(v string) *ListPoolsResponseBodyPools {
	s.Status = &v
	return s
}

func (s *ListPoolsResponseBodyPools) SetZoneId(v string) *ListPoolsResponseBodyPools {
	s.ZoneId = &v
	return s
}

func (s *ListPoolsResponseBodyPools) Validate() error {
	return dara.Validate(s)
}

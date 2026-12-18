// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDiskPoolsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *ListDiskPoolsRequest
	GetClientToken() *string
	SetDiskPoolIds(v []*string) *ListDiskPoolsRequest
	GetDiskPoolIds() []*string
	SetDiskPoolName(v string) *ListDiskPoolsRequest
	GetDiskPoolName() *string
	SetMaxResults(v int32) *ListDiskPoolsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListDiskPoolsRequest
	GetNextToken() *string
	SetPageNumber(v int32) *ListDiskPoolsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListDiskPoolsRequest
	GetPageSize() *int32
	SetRegionId(v string) *ListDiskPoolsRequest
	GetRegionId() *string
	SetStatus(v []*string) *ListDiskPoolsRequest
	GetStatus() []*string
	SetZoneId(v string) *ListDiskPoolsRequest
	GetZoneId() *string
}

type ListDiskPoolsRequest struct {
	// The client token, which is a string used as an identifier for the client request.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-42665544****
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The IDs of the DiskPool instances.
	//
	// example:
	//
	// []
	DiskPoolIds []*string `json:"DiskPoolIds,omitempty" xml:"DiskPoolIds,omitempty" type:"Repeated"`
	// The name of the DiskPool.
	//
	// example:
	//
	// test
	DiskPoolName *string `json:"DiskPoolName,omitempty" xml:"DiskPoolName,omitempty"`
	// The maximum number of results to return for a token-based query.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The query token. The value is the NextToken value returned by the previous API call.
	//
	// example:
	//
	// e71d8a535bd9c****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The paging settings for the number of entries per page in a paged query.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The region ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-shanghai
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The statuses of the DiskPool instances.
	//
	// example:
	//
	// []
	Status []*string `json:"Status,omitempty" xml:"Status,omitempty" type:"Repeated"`
	// The zone ID.
	//
	// example:
	//
	// cn-shanghai-f
	ZoneId *string `json:"ZoneId,omitempty" xml:"ZoneId,omitempty"`
}

func (s ListDiskPoolsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListDiskPoolsRequest) GoString() string {
	return s.String()
}

func (s *ListDiskPoolsRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *ListDiskPoolsRequest) GetDiskPoolIds() []*string {
	return s.DiskPoolIds
}

func (s *ListDiskPoolsRequest) GetDiskPoolName() *string {
	return s.DiskPoolName
}

func (s *ListDiskPoolsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListDiskPoolsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListDiskPoolsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListDiskPoolsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListDiskPoolsRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ListDiskPoolsRequest) GetStatus() []*string {
	return s.Status
}

func (s *ListDiskPoolsRequest) GetZoneId() *string {
	return s.ZoneId
}

func (s *ListDiskPoolsRequest) SetClientToken(v string) *ListDiskPoolsRequest {
	s.ClientToken = &v
	return s
}

func (s *ListDiskPoolsRequest) SetDiskPoolIds(v []*string) *ListDiskPoolsRequest {
	s.DiskPoolIds = v
	return s
}

func (s *ListDiskPoolsRequest) SetDiskPoolName(v string) *ListDiskPoolsRequest {
	s.DiskPoolName = &v
	return s
}

func (s *ListDiskPoolsRequest) SetMaxResults(v int32) *ListDiskPoolsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListDiskPoolsRequest) SetNextToken(v string) *ListDiskPoolsRequest {
	s.NextToken = &v
	return s
}

func (s *ListDiskPoolsRequest) SetPageNumber(v int32) *ListDiskPoolsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListDiskPoolsRequest) SetPageSize(v int32) *ListDiskPoolsRequest {
	s.PageSize = &v
	return s
}

func (s *ListDiskPoolsRequest) SetRegionId(v string) *ListDiskPoolsRequest {
	s.RegionId = &v
	return s
}

func (s *ListDiskPoolsRequest) SetStatus(v []*string) *ListDiskPoolsRequest {
	s.Status = v
	return s
}

func (s *ListDiskPoolsRequest) SetZoneId(v string) *ListDiskPoolsRequest {
	s.ZoneId = &v
	return s
}

func (s *ListDiskPoolsRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDataDistResultRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAppId(v string) *DescribeDataDistResultRequest
	GetAppId() *string
	SetDataNames(v string) *DescribeDataDistResultRequest
	GetDataNames() *string
	SetDataVersions(v string) *DescribeDataDistResultRequest
	GetDataVersions() *string
	SetEnsRegionIds(v []*string) *DescribeDataDistResultRequest
	GetEnsRegionIds() []*string
	SetInstanceIds(v string) *DescribeDataDistResultRequest
	GetInstanceIds() *string
	SetMaxDate(v string) *DescribeDataDistResultRequest
	GetMaxDate() *string
	SetMinDate(v string) *DescribeDataDistResultRequest
	GetMinDate() *string
	SetPageNumber(v int32) *DescribeDataDistResultRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeDataDistResultRequest
	GetPageSize() *int32
}

type DescribeDataDistResultRequest struct {
	// The application ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// e76f8985-7965-41fc-925b-9648bb6bf650
	AppId *string `json:"AppId,omitempty" xml:"AppId,omitempty"`
	// The names of the data files. This parameter is used as a filter condition for the query. You can specify multiple names separated by commas (,). By default, all data files are queried.
	//
	// example:
	//
	// cloudgame-shanghai/deploy_app/20220215/1644895216305ACG_M21B-ota-1.1.2-D-0215.0628_V1_0002-pre-weiduan.zip
	DataNames *string `json:"DataNames,omitempty" xml:"DataNames,omitempty"`
	// The version numbers of the data files. This parameter is used as a filter condition for the query. You can specify multiple version numbers separated by commas (,). By default, all versions are queried.
	//
	// example:
	//
	// 4885
	DataVersions *string `json:"DataVersions,omitempty" xml:"DataVersions,omitempty"`
	// The IDs of the ENS edge zones.
	EnsRegionIds []*string `json:"EnsRegionIds,omitempty" xml:"EnsRegionIds,omitempty" type:"Repeated"`
	// The list of edge instance IDs. This parameter is used as a filter condition for the query. You can specify multiple instance IDs separated by commas (,). By default, all instance IDs are queried.
	//
	// example:
	//
	// i-7ecpqvkicnchxccozrp,i-6ecpqvkicnchxccozrp
	InstanceIds *string `json:"InstanceIds,omitempty" xml:"InstanceIds,omitempty"`
	// The end time of the query. Specify the time in the yyyy-MM-dd format. By default, no time limit is applied.
	//
	// example:
	//
	// 2022-02-01
	MaxDate *string `json:"MaxDate,omitempty" xml:"MaxDate,omitempty"`
	// The start time of the query. Specify the time in the yyyy-MM-dd format. By default, no time limit is applied.
	//
	// example:
	//
	// 2022-01-02
	MinDate *string `json:"MinDate,omitempty" xml:"MinDate,omitempty"`
	// The page number. Pages start from 1. You do not need to specify this parameter when you export all information.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries to return per page in a paging query. You do not need to specify this parameter when you export all entries.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
}

func (s DescribeDataDistResultRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeDataDistResultRequest) GoString() string {
	return s.String()
}

func (s *DescribeDataDistResultRequest) GetAppId() *string {
	return s.AppId
}

func (s *DescribeDataDistResultRequest) GetDataNames() *string {
	return s.DataNames
}

func (s *DescribeDataDistResultRequest) GetDataVersions() *string {
	return s.DataVersions
}

func (s *DescribeDataDistResultRequest) GetEnsRegionIds() []*string {
	return s.EnsRegionIds
}

func (s *DescribeDataDistResultRequest) GetInstanceIds() *string {
	return s.InstanceIds
}

func (s *DescribeDataDistResultRequest) GetMaxDate() *string {
	return s.MaxDate
}

func (s *DescribeDataDistResultRequest) GetMinDate() *string {
	return s.MinDate
}

func (s *DescribeDataDistResultRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeDataDistResultRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeDataDistResultRequest) SetAppId(v string) *DescribeDataDistResultRequest {
	s.AppId = &v
	return s
}

func (s *DescribeDataDistResultRequest) SetDataNames(v string) *DescribeDataDistResultRequest {
	s.DataNames = &v
	return s
}

func (s *DescribeDataDistResultRequest) SetDataVersions(v string) *DescribeDataDistResultRequest {
	s.DataVersions = &v
	return s
}

func (s *DescribeDataDistResultRequest) SetEnsRegionIds(v []*string) *DescribeDataDistResultRequest {
	s.EnsRegionIds = v
	return s
}

func (s *DescribeDataDistResultRequest) SetInstanceIds(v string) *DescribeDataDistResultRequest {
	s.InstanceIds = &v
	return s
}

func (s *DescribeDataDistResultRequest) SetMaxDate(v string) *DescribeDataDistResultRequest {
	s.MaxDate = &v
	return s
}

func (s *DescribeDataDistResultRequest) SetMinDate(v string) *DescribeDataDistResultRequest {
	s.MinDate = &v
	return s
}

func (s *DescribeDataDistResultRequest) SetPageNumber(v int32) *DescribeDataDistResultRequest {
	s.PageNumber = &v
	return s
}

func (s *DescribeDataDistResultRequest) SetPageSize(v int32) *DescribeDataDistResultRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeDataDistResultRequest) Validate() error {
	return dara.Validate(s)
}

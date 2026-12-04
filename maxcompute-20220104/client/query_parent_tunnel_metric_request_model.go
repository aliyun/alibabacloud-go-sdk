// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryParentTunnelMetricRequest interface {
	dara.Model
	String() string
	GoString() string
	SetGroupList(v []*string) *QueryParentTunnelMetricRequest
	GetGroupList() []*string
	SetInterval(v int64) *QueryParentTunnelMetricRequest
	GetInterval() *int64
	SetParentQuotaNickname(v string) *QueryParentTunnelMetricRequest
	GetParentQuotaNickname() *string
	SetEndTime(v int64) *QueryParentTunnelMetricRequest
	GetEndTime() *int64
	SetStartTime(v int64) *QueryParentTunnelMetricRequest
	GetStartTime() *int64
	SetStrategy(v string) *QueryParentTunnelMetricRequest
	GetStrategy() *string
}

type QueryParentTunnelMetricRequest struct {
	// The list of grouping dimensions. Supported values are quota and project. The project dimension is only applicable to the slot usage of the default Tunnel.
	GroupList []*string `json:"groupList,omitempty" xml:"groupList,omitempty" type:"Repeated"`
	// The sampling interval in seconds. Valid values: 60, 300, and 900. If this parameter is explicitly specified, the maximum query span is 3 days. If this parameter is omitted, the interval is automatically selected based on the duration.
	//
	// example:
	//
	// 60
	Interval *int64 `json:"interval,omitempty" xml:"interval,omitempty"`
	// The level-1 Tunnel quota selection. Set this parameter to default to query the default Tunnel. If this parameter is omitted, the summary of exclusive Tunnels is queried.
	//
	// example:
	//
	// default
	ParentQuotaNickname *string `json:"parentQuotaNickname,omitempty" xml:"parentQuotaNickname,omitempty"`
	// The end time of the query, represented as a UNIX timestamp in seconds. The value must be greater than startTime.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1767229200
	EndTime *int64 `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// The start time of the query, represented as a UNIX timestamp in seconds. The maximum query span is 7 days.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1767225600
	StartTime *int64 `json:"startTime,omitempty" xml:"startTime,omitempty"`
	// The aggregation method within the sampling window. Valid values:
	//
	// - max: the maximum value.
	//
	// - avg: the average value.
	//
	// Default value: max.
	//
	// example:
	//
	// max
	Strategy *string `json:"strategy,omitempty" xml:"strategy,omitempty"`
}

func (s QueryParentTunnelMetricRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryParentTunnelMetricRequest) GoString() string {
	return s.String()
}

func (s *QueryParentTunnelMetricRequest) GetGroupList() []*string {
	return s.GroupList
}

func (s *QueryParentTunnelMetricRequest) GetInterval() *int64 {
	return s.Interval
}

func (s *QueryParentTunnelMetricRequest) GetParentQuotaNickname() *string {
	return s.ParentQuotaNickname
}

func (s *QueryParentTunnelMetricRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *QueryParentTunnelMetricRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *QueryParentTunnelMetricRequest) GetStrategy() *string {
	return s.Strategy
}

func (s *QueryParentTunnelMetricRequest) SetGroupList(v []*string) *QueryParentTunnelMetricRequest {
	s.GroupList = v
	return s
}

func (s *QueryParentTunnelMetricRequest) SetInterval(v int64) *QueryParentTunnelMetricRequest {
	s.Interval = &v
	return s
}

func (s *QueryParentTunnelMetricRequest) SetParentQuotaNickname(v string) *QueryParentTunnelMetricRequest {
	s.ParentQuotaNickname = &v
	return s
}

func (s *QueryParentTunnelMetricRequest) SetEndTime(v int64) *QueryParentTunnelMetricRequest {
	s.EndTime = &v
	return s
}

func (s *QueryParentTunnelMetricRequest) SetStartTime(v int64) *QueryParentTunnelMetricRequest {
	s.StartTime = &v
	return s
}

func (s *QueryParentTunnelMetricRequest) SetStrategy(v string) *QueryParentTunnelMetricRequest {
	s.Strategy = &v
	return s
}

func (s *QueryParentTunnelMetricRequest) Validate() error {
	return dara.Validate(s)
}

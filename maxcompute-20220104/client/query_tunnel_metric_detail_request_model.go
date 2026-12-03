// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryTunnelMetricDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAscOrder(v bool) *QueryTunnelMetricDetailRequest
	GetAscOrder() *bool
	SetCodeList(v []*int64) *QueryTunnelMetricDetailRequest
	GetCodeList() []*int64
	SetGroupList(v []*string) *QueryTunnelMetricDetailRequest
	GetGroupList() []*string
	SetLimit(v int64) *QueryTunnelMetricDetailRequest
	GetLimit() *int64
	SetOperationList(v []*string) *QueryTunnelMetricDetailRequest
	GetOperationList() []*string
	SetOrderColumn(v string) *QueryTunnelMetricDetailRequest
	GetOrderColumn() *string
	SetProject(v string) *QueryTunnelMetricDetailRequest
	GetProject() *string
	SetQuotaNickname(v string) *QueryTunnelMetricDetailRequest
	GetQuotaNickname() *string
	SetTableList(v []*string) *QueryTunnelMetricDetailRequest
	GetTableList() []*string
	SetEndTime(v int64) *QueryTunnelMetricDetailRequest
	GetEndTime() *int64
	SetStartTime(v int64) *QueryTunnelMetricDetailRequest
	GetStartTime() *int64
}

type QueryTunnelMetricDetailRequest struct {
	// Specifies whether to sort in ascending order.
	//
	// example:
	//
	// false
	AscOrder *bool `json:"ascOrder,omitempty" xml:"ascOrder,omitempty"`
	// The list of error codes.
	CodeList []*int64 `json:"codeList,omitempty" xml:"codeList,omitempty" type:"Repeated"`
	// The list of grouping criteria.
	GroupList []*string `json:"groupList,omitempty" xml:"groupList,omitempty" type:"Repeated"`
	// The maximum number of query results to return. Default value: 10. Maximum value: 100.
	//
	// example:
	//
	// 10
	Limit *int64 `json:"limit,omitempty" xml:"limit,omitempty"`
	// The list of operation types.
	OperationList []*string `json:"operationList,omitempty" xml:"operationList,omitempty" type:"Repeated"`
	// The sort column.
	//
	// example:
	//
	// maxValue
	OrderColumn *string `json:"orderColumn,omitempty" xml:"orderColumn,omitempty"`
	// The name of the project.
	//
	// example:
	//
	// project_a
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
	// The nickname of the Tunnel level-2 quota.
	//
	// The nickname of a shared quota is default.
	//
	// The nickname of an exclusive quota is in the format of quotaNickname#subQuotaNickname.
	//
	// example:
	//
	// quota_A
	QuotaNickname *string `json:"quotaNickname,omitempty" xml:"quotaNickname,omitempty"`
	// The list of table names.
	//
	// Tables belong to a project. Therefore, if tableList is not empty, project cannot be empty.
	TableList []*string `json:"tableList,omitempty" xml:"tableList,omitempty" type:"Repeated"`
	// The end time of the query time range. The value is a UNIX timestamp in seconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1735536322
	EndTime *int64 `json:"endTime,omitempty" xml:"endTime,omitempty"`
	// The start time of the query time range. The value is a UNIX timestamp in seconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1735534322
	StartTime *int64 `json:"startTime,omitempty" xml:"startTime,omitempty"`
}

func (s QueryTunnelMetricDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryTunnelMetricDetailRequest) GoString() string {
	return s.String()
}

func (s *QueryTunnelMetricDetailRequest) GetAscOrder() *bool {
	return s.AscOrder
}

func (s *QueryTunnelMetricDetailRequest) GetCodeList() []*int64 {
	return s.CodeList
}

func (s *QueryTunnelMetricDetailRequest) GetGroupList() []*string {
	return s.GroupList
}

func (s *QueryTunnelMetricDetailRequest) GetLimit() *int64 {
	return s.Limit
}

func (s *QueryTunnelMetricDetailRequest) GetOperationList() []*string {
	return s.OperationList
}

func (s *QueryTunnelMetricDetailRequest) GetOrderColumn() *string {
	return s.OrderColumn
}

func (s *QueryTunnelMetricDetailRequest) GetProject() *string {
	return s.Project
}

func (s *QueryTunnelMetricDetailRequest) GetQuotaNickname() *string {
	return s.QuotaNickname
}

func (s *QueryTunnelMetricDetailRequest) GetTableList() []*string {
	return s.TableList
}

func (s *QueryTunnelMetricDetailRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *QueryTunnelMetricDetailRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *QueryTunnelMetricDetailRequest) SetAscOrder(v bool) *QueryTunnelMetricDetailRequest {
	s.AscOrder = &v
	return s
}

func (s *QueryTunnelMetricDetailRequest) SetCodeList(v []*int64) *QueryTunnelMetricDetailRequest {
	s.CodeList = v
	return s
}

func (s *QueryTunnelMetricDetailRequest) SetGroupList(v []*string) *QueryTunnelMetricDetailRequest {
	s.GroupList = v
	return s
}

func (s *QueryTunnelMetricDetailRequest) SetLimit(v int64) *QueryTunnelMetricDetailRequest {
	s.Limit = &v
	return s
}

func (s *QueryTunnelMetricDetailRequest) SetOperationList(v []*string) *QueryTunnelMetricDetailRequest {
	s.OperationList = v
	return s
}

func (s *QueryTunnelMetricDetailRequest) SetOrderColumn(v string) *QueryTunnelMetricDetailRequest {
	s.OrderColumn = &v
	return s
}

func (s *QueryTunnelMetricDetailRequest) SetProject(v string) *QueryTunnelMetricDetailRequest {
	s.Project = &v
	return s
}

func (s *QueryTunnelMetricDetailRequest) SetQuotaNickname(v string) *QueryTunnelMetricDetailRequest {
	s.QuotaNickname = &v
	return s
}

func (s *QueryTunnelMetricDetailRequest) SetTableList(v []*string) *QueryTunnelMetricDetailRequest {
	s.TableList = v
	return s
}

func (s *QueryTunnelMetricDetailRequest) SetEndTime(v int64) *QueryTunnelMetricDetailRequest {
	s.EndTime = &v
	return s
}

func (s *QueryTunnelMetricDetailRequest) SetStartTime(v int64) *QueryTunnelMetricDetailRequest {
	s.StartTime = &v
	return s
}

func (s *QueryTunnelMetricDetailRequest) Validate() error {
	return dara.Validate(s)
}

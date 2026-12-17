// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSubscriptionAndNotifyStrategiesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListSubscriptionAndNotifyStrategiesRequest
	GetMaxResults() *int32
	SetName(v string) *ListSubscriptionAndNotifyStrategiesRequest
	GetName() *string
	SetNextToken(v string) *ListSubscriptionAndNotifyStrategiesRequest
	GetNextToken() *string
	SetOrderBy(v string) *ListSubscriptionAndNotifyStrategiesRequest
	GetOrderBy() *string
	SetOrderDesc(v string) *ListSubscriptionAndNotifyStrategiesRequest
	GetOrderDesc() *string
	SetWorkspace(v string) *ListSubscriptionAndNotifyStrategiesRequest
	GetWorkspace() *string
}

type ListSubscriptionAndNotifyStrategiesRequest struct {
	// The maximum number of entries to return per page. If you do not specify this parameter or specify a value less than or equal to 0, the default value 20 is used. If you specify a value greater than 100, the value 100 is used.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The search keyword for the subscription and notification policy name. Fuzzy matching is supported.
	//
	// example:
	//
	// Core
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The pagination token. This parameter is optional when you query the first page. To query the next page, pass the `nextToken` value returned in the previous response.
	//
	// example:
	//
	// eyJwIjoyLCJzIjoyMH0
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The field used to sort the results. `createTime` sorts the results by creation time, and `updateTime` sorts the results by update time. If this parameter is not specified, the results are sorted by creation time.
	//
	// example:
	//
	// updateTime
	OrderBy *string `json:"orderBy,omitempty" xml:"orderBy,omitempty"`
	// The sort order. `asc` indicates ascending order, and `desc` indicates descending order. If this parameter is not specified, the results are sorted in descending order.
	//
	// example:
	//
	// asc
	OrderDesc *string `json:"orderDesc,omitempty" xml:"orderDesc,omitempty"`
	// The identifier of the workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// workspace-test-001
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListSubscriptionAndNotifyStrategiesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSubscriptionAndNotifyStrategiesRequest) GoString() string {
	return s.String()
}

func (s *ListSubscriptionAndNotifyStrategiesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListSubscriptionAndNotifyStrategiesRequest) GetName() *string {
	return s.Name
}

func (s *ListSubscriptionAndNotifyStrategiesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListSubscriptionAndNotifyStrategiesRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *ListSubscriptionAndNotifyStrategiesRequest) GetOrderDesc() *string {
	return s.OrderDesc
}

func (s *ListSubscriptionAndNotifyStrategiesRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListSubscriptionAndNotifyStrategiesRequest) SetMaxResults(v int32) *ListSubscriptionAndNotifyStrategiesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListSubscriptionAndNotifyStrategiesRequest) SetName(v string) *ListSubscriptionAndNotifyStrategiesRequest {
	s.Name = &v
	return s
}

func (s *ListSubscriptionAndNotifyStrategiesRequest) SetNextToken(v string) *ListSubscriptionAndNotifyStrategiesRequest {
	s.NextToken = &v
	return s
}

func (s *ListSubscriptionAndNotifyStrategiesRequest) SetOrderBy(v string) *ListSubscriptionAndNotifyStrategiesRequest {
	s.OrderBy = &v
	return s
}

func (s *ListSubscriptionAndNotifyStrategiesRequest) SetOrderDesc(v string) *ListSubscriptionAndNotifyStrategiesRequest {
	s.OrderDesc = &v
	return s
}

func (s *ListSubscriptionAndNotifyStrategiesRequest) SetWorkspace(v string) *ListSubscriptionAndNotifyStrategiesRequest {
	s.Workspace = &v
	return s
}

func (s *ListSubscriptionAndNotifyStrategiesRequest) Validate() error {
	return dara.Validate(s)
}

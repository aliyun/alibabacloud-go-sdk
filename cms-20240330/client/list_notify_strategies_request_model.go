// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListNotifyStrategiesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDirection(v string) *ListNotifyStrategiesRequest
	GetDirection() *string
	SetEnable(v bool) *ListNotifyStrategiesRequest
	GetEnable() *bool
	SetMaxResults(v int32) *ListNotifyStrategiesRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListNotifyStrategiesRequest
	GetNextToken() *string
	SetNotifyStrategyId(v string) *ListNotifyStrategiesRequest
	GetNotifyStrategyId() *string
	SetNotifyStrategyIds(v string) *ListNotifyStrategiesRequest
	GetNotifyStrategyIds() *string
	SetNotifyStrategyName(v string) *ListNotifyStrategiesRequest
	GetNotifyStrategyName() *string
	SetOrderBy(v string) *ListNotifyStrategiesRequest
	GetOrderBy() *string
	SetWorkspace(v string) *ListNotifyStrategiesRequest
	GetWorkspace() *string
}

type ListNotifyStrategiesRequest struct {
	// The sort order. Valid values:
	//
	// - **asc**: Ascending order.
	//
	// - **desc**: Descending order.
	//
	// example:
	//
	// asc
	Direction *string `json:"direction,omitempty" xml:"direction,omitempty"`
	// Specifies whether the policy is enabled.
	//
	// example:
	//
	// false
	Enable *bool `json:"enable,omitempty" xml:"enable,omitempty"`
	// The maximum number of results per page.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token.
	//
	// example:
	//
	// VGhpcy1pcy1hLXNhbXBsZQ==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The UUID of the notification policy.
	//
	// example:
	//
	// 12312-31-23-123-1-23123
	NotifyStrategyId *string `json:"notifyStrategyId,omitempty" xml:"notifyStrategyId,omitempty"`
	// The list of notification policy IDs. The example shows only a single policy ID in string format. The current list processing logic does not use this field for filtering. To filter by ID, use notifyStrategyId.
	//
	// example:
	//
	// 12312-31-23-123-1-23123
	NotifyStrategyIds *string `json:"notifyStrategyIds,omitempty" xml:"notifyStrategyIds,omitempty"`
	// The policy name.
	//
	// example:
	//
	// Test policy
	NotifyStrategyName *string `json:"notifyStrategyName,omitempty" xml:"notifyStrategyName,omitempty"`
	// The field by which to sort the results. Valid values:
	//
	// - createTime
	//
	// - updateTime
	//
	// - enable
	//
	// example:
	//
	// enable
	OrderBy *string `json:"orderBy,omitempty" xml:"orderBy,omitempty"`
	// The workspace name.
	//
	// example:
	//
	// workspace-test
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ListNotifyStrategiesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListNotifyStrategiesRequest) GoString() string {
	return s.String()
}

func (s *ListNotifyStrategiesRequest) GetDirection() *string {
	return s.Direction
}

func (s *ListNotifyStrategiesRequest) GetEnable() *bool {
	return s.Enable
}

func (s *ListNotifyStrategiesRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListNotifyStrategiesRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListNotifyStrategiesRequest) GetNotifyStrategyId() *string {
	return s.NotifyStrategyId
}

func (s *ListNotifyStrategiesRequest) GetNotifyStrategyIds() *string {
	return s.NotifyStrategyIds
}

func (s *ListNotifyStrategiesRequest) GetNotifyStrategyName() *string {
	return s.NotifyStrategyName
}

func (s *ListNotifyStrategiesRequest) GetOrderBy() *string {
	return s.OrderBy
}

func (s *ListNotifyStrategiesRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *ListNotifyStrategiesRequest) SetDirection(v string) *ListNotifyStrategiesRequest {
	s.Direction = &v
	return s
}

func (s *ListNotifyStrategiesRequest) SetEnable(v bool) *ListNotifyStrategiesRequest {
	s.Enable = &v
	return s
}

func (s *ListNotifyStrategiesRequest) SetMaxResults(v int32) *ListNotifyStrategiesRequest {
	s.MaxResults = &v
	return s
}

func (s *ListNotifyStrategiesRequest) SetNextToken(v string) *ListNotifyStrategiesRequest {
	s.NextToken = &v
	return s
}

func (s *ListNotifyStrategiesRequest) SetNotifyStrategyId(v string) *ListNotifyStrategiesRequest {
	s.NotifyStrategyId = &v
	return s
}

func (s *ListNotifyStrategiesRequest) SetNotifyStrategyIds(v string) *ListNotifyStrategiesRequest {
	s.NotifyStrategyIds = &v
	return s
}

func (s *ListNotifyStrategiesRequest) SetNotifyStrategyName(v string) *ListNotifyStrategiesRequest {
	s.NotifyStrategyName = &v
	return s
}

func (s *ListNotifyStrategiesRequest) SetOrderBy(v string) *ListNotifyStrategiesRequest {
	s.OrderBy = &v
	return s
}

func (s *ListNotifyStrategiesRequest) SetWorkspace(v string) *ListNotifyStrategiesRequest {
	s.Workspace = &v
	return s
}

func (s *ListNotifyStrategiesRequest) Validate() error {
	return dara.Validate(s)
}

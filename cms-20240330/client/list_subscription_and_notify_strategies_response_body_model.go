// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSubscriptionAndNotifyStrategiesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListSubscriptionAndNotifyStrategiesResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListSubscriptionAndNotifyStrategiesResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListSubscriptionAndNotifyStrategiesResponseBody
	GetRequestId() *string
	SetSubscriptionAndNotifyStrategyList(v []*SubscriptionAndNotifyStrategyForListView) *ListSubscriptionAndNotifyStrategiesResponseBody
	GetSubscriptionAndNotifyStrategyList() []*SubscriptionAndNotifyStrategyForListView
	SetTotalCount(v int64) *ListSubscriptionAndNotifyStrategiesResponseBody
	GetTotalCount() *int64
}

type ListSubscriptionAndNotifyStrategiesResponseBody struct {
	// The maximum number of entries returned in the current request.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token used to query the next page. To query the next page, pass this value as the `nextToken` parameter in the next request. If an empty string is returned, no more pages are available.
	//
	// example:
	//
	// eyJwIjoyLCJzIjoyMH0
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 3e1b8cb2-32eb-4b56-99dd-36b891cf4ec4
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The list of subscription and notification policies returned on the current page.
	SubscriptionAndNotifyStrategyList []*SubscriptionAndNotifyStrategyForListView `json:"subscriptionAndNotifyStrategyList,omitempty" xml:"subscriptionAndNotifyStrategyList,omitempty" type:"Repeated"`
	// The total number of entries. The actual total number is returned on the first page, and -1 is returned on subsequent pages.
	//
	// example:
	//
	// 58
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListSubscriptionAndNotifyStrategiesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListSubscriptionAndNotifyStrategiesResponseBody) GoString() string {
	return s.String()
}

func (s *ListSubscriptionAndNotifyStrategiesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListSubscriptionAndNotifyStrategiesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListSubscriptionAndNotifyStrategiesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListSubscriptionAndNotifyStrategiesResponseBody) GetSubscriptionAndNotifyStrategyList() []*SubscriptionAndNotifyStrategyForListView {
	return s.SubscriptionAndNotifyStrategyList
}

func (s *ListSubscriptionAndNotifyStrategiesResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListSubscriptionAndNotifyStrategiesResponseBody) SetMaxResults(v int32) *ListSubscriptionAndNotifyStrategiesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListSubscriptionAndNotifyStrategiesResponseBody) SetNextToken(v string) *ListSubscriptionAndNotifyStrategiesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListSubscriptionAndNotifyStrategiesResponseBody) SetRequestId(v string) *ListSubscriptionAndNotifyStrategiesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListSubscriptionAndNotifyStrategiesResponseBody) SetSubscriptionAndNotifyStrategyList(v []*SubscriptionAndNotifyStrategyForListView) *ListSubscriptionAndNotifyStrategiesResponseBody {
	s.SubscriptionAndNotifyStrategyList = v
	return s
}

func (s *ListSubscriptionAndNotifyStrategiesResponseBody) SetTotalCount(v int64) *ListSubscriptionAndNotifyStrategiesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListSubscriptionAndNotifyStrategiesResponseBody) Validate() error {
	if s.SubscriptionAndNotifyStrategyList != nil {
		for _, item := range s.SubscriptionAndNotifyStrategyList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

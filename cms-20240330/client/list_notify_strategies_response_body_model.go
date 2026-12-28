// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListNotifyStrategiesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListNotifyStrategiesResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListNotifyStrategiesResponseBody
	GetNextToken() *string
	SetNotifyStrategyList(v []*NotifyStrategyForView) *ListNotifyStrategiesResponseBody
	GetNotifyStrategyList() []*NotifyStrategyForView
	SetRequestId(v string) *ListNotifyStrategiesResponseBody
	GetRequestId() *string
}

type ListNotifyStrategiesResponseBody struct {
	// The maximum number of records returned in this request.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The token for the next page. A value of null indicates that no more pages are available.
	//
	// example:
	//
	// VGhpcy1pcy1hLXNhbXBsZQ==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The list of notification policies.
	NotifyStrategyList []*NotifyStrategyForView `json:"notifyStrategyList,omitempty" xml:"notifyStrategyList,omitempty" type:"Repeated"`
	// The unique ID of the request.
	//
	// example:
	//
	// 264C3E89-XXXX-XXXX-XXXX-CE9C2196C7DC
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListNotifyStrategiesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListNotifyStrategiesResponseBody) GoString() string {
	return s.String()
}

func (s *ListNotifyStrategiesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListNotifyStrategiesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListNotifyStrategiesResponseBody) GetNotifyStrategyList() []*NotifyStrategyForView {
	return s.NotifyStrategyList
}

func (s *ListNotifyStrategiesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListNotifyStrategiesResponseBody) SetMaxResults(v int32) *ListNotifyStrategiesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListNotifyStrategiesResponseBody) SetNextToken(v string) *ListNotifyStrategiesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListNotifyStrategiesResponseBody) SetNotifyStrategyList(v []*NotifyStrategyForView) *ListNotifyStrategiesResponseBody {
	s.NotifyStrategyList = v
	return s
}

func (s *ListNotifyStrategiesResponseBody) SetRequestId(v string) *ListNotifyStrategiesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListNotifyStrategiesResponseBody) Validate() error {
	if s.NotifyStrategyList != nil {
		for _, item := range s.NotifyStrategyList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

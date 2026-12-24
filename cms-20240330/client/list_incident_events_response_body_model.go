// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentEventsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEventList(v []*IncidentEventForView) *ListIncidentEventsResponseBody
	GetEventList() []*IncidentEventForView
	SetMaxResults(v int32) *ListIncidentEventsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListIncidentEventsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListIncidentEventsResponseBody
	GetRequestId() *string
	SetTotal(v int64) *ListIncidentEventsResponseBody
	GetTotal() *int64
}

type ListIncidentEventsResponseBody struct {
	// The list of events associated with the incident.
	EventList []*IncidentEventForView `json:"eventList,omitempty" xml:"eventList,omitempty" type:"Repeated"`
	// The maximum number of records returned for the current request.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token.
	//
	// example:
	//
	// eyJjdXJzb3IiOjEwfQ==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 3B311FD9-A60B-55E0-A896-A0C73*********
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of records.
	//
	// example:
	//
	// 8
	Total *int64 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s ListIncidentEventsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentEventsResponseBody) GoString() string {
	return s.String()
}

func (s *ListIncidentEventsResponseBody) GetEventList() []*IncidentEventForView {
	return s.EventList
}

func (s *ListIncidentEventsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListIncidentEventsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListIncidentEventsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListIncidentEventsResponseBody) GetTotal() *int64 {
	return s.Total
}

func (s *ListIncidentEventsResponseBody) SetEventList(v []*IncidentEventForView) *ListIncidentEventsResponseBody {
	s.EventList = v
	return s
}

func (s *ListIncidentEventsResponseBody) SetMaxResults(v int32) *ListIncidentEventsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListIncidentEventsResponseBody) SetNextToken(v string) *ListIncidentEventsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListIncidentEventsResponseBody) SetRequestId(v string) *ListIncidentEventsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListIncidentEventsResponseBody) SetTotal(v int64) *ListIncidentEventsResponseBody {
	s.Total = &v
	return s
}

func (s *ListIncidentEventsResponseBody) Validate() error {
	if s.EventList != nil {
		for _, item := range s.EventList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

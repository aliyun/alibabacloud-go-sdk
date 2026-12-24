// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentTimelinesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListIncidentTimelinesResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListIncidentTimelinesResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListIncidentTimelinesResponseBody
	GetRequestId() *string
	SetTimelineList(v []*IncidentTimelineForView) *ListIncidentTimelinesResponseBody
	GetTimelineList() []*IncidentTimelineForView
	SetTotal(v int64) *ListIncidentTimelinesResponseBody
	GetTotal() *int64
}

type ListIncidentTimelinesResponseBody struct {
	// The maximum number of records returned for the current request.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token used to retrieve the next page of results. To query the next page, pass this value as the nextToken request parameter.
	//
	// example:
	//
	// dGltZWxpbmUtcGFnZS1leGFtcGxl
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// Id of the request
	//
	// example:
	//
	// A1234567-1234-1234-1234-123456789012
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The list of incident timeline events.
	TimelineList []*IncidentTimelineForView `json:"timelineList,omitempty" xml:"timelineList,omitempty" type:"Repeated"`
	// The total number of records.
	//
	// example:
	//
	// 5
	Total *int64 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s ListIncidentTimelinesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentTimelinesResponseBody) GoString() string {
	return s.String()
}

func (s *ListIncidentTimelinesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListIncidentTimelinesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListIncidentTimelinesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListIncidentTimelinesResponseBody) GetTimelineList() []*IncidentTimelineForView {
	return s.TimelineList
}

func (s *ListIncidentTimelinesResponseBody) GetTotal() *int64 {
	return s.Total
}

func (s *ListIncidentTimelinesResponseBody) SetMaxResults(v int32) *ListIncidentTimelinesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListIncidentTimelinesResponseBody) SetNextToken(v string) *ListIncidentTimelinesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListIncidentTimelinesResponseBody) SetRequestId(v string) *ListIncidentTimelinesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListIncidentTimelinesResponseBody) SetTimelineList(v []*IncidentTimelineForView) *ListIncidentTimelinesResponseBody {
	s.TimelineList = v
	return s
}

func (s *ListIncidentTimelinesResponseBody) SetTotal(v int64) *ListIncidentTimelinesResponseBody {
	s.Total = &v
	return s
}

func (s *ListIncidentTimelinesResponseBody) Validate() error {
	if s.TimelineList != nil {
		for _, item := range s.TimelineList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

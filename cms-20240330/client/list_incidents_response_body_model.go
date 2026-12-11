// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetIncidentList(v []*IncidentForView) *ListIncidentsResponseBody
	GetIncidentList() []*IncidentForView
	SetMaxResults(v int32) *ListIncidentsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListIncidentsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListIncidentsResponseBody
	GetRequestId() *string
	SetTotal(v int64) *ListIncidentsResponseBody
	GetTotal() *int64
}

type ListIncidentsResponseBody struct {
	// The incident list data.
	IncidentList []*IncidentForView `json:"incidentList,omitempty" xml:"incidentList,omitempty" type:"Repeated"`
	// The maximum number of records returned for the current request.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token.
	//
	// example:
	//
	// aW5jaWRlbnQtbmV4dC1wYWdlLTI=
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 8FDE2569-626B-5176-9844-28877A*****
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 5
	Total *int64 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s ListIncidentsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentsResponseBody) GoString() string {
	return s.String()
}

func (s *ListIncidentsResponseBody) GetIncidentList() []*IncidentForView {
	return s.IncidentList
}

func (s *ListIncidentsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListIncidentsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListIncidentsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListIncidentsResponseBody) GetTotal() *int64 {
	return s.Total
}

func (s *ListIncidentsResponseBody) SetIncidentList(v []*IncidentForView) *ListIncidentsResponseBody {
	s.IncidentList = v
	return s
}

func (s *ListIncidentsResponseBody) SetMaxResults(v int32) *ListIncidentsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListIncidentsResponseBody) SetNextToken(v string) *ListIncidentsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListIncidentsResponseBody) SetRequestId(v string) *ListIncidentsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListIncidentsResponseBody) SetTotal(v int64) *ListIncidentsResponseBody {
	s.Total = &v
	return s
}

func (s *ListIncidentsResponseBody) Validate() error {
	if s.IncidentList != nil {
		for _, item := range s.IncidentList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

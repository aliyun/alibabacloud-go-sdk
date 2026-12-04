// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSatellitesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListSatellitesResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListSatellitesResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListSatellitesResponseBody
	GetRequestId() *string
	SetSatellites(v []*ListSatellitesResponseBodySatellites) *ListSatellitesResponseBody
	GetSatellites() []*ListSatellitesResponseBodySatellites
	SetTotal(v int64) *ListSatellitesResponseBody
	GetTotal() *int64
}

type ListSatellitesResponseBody struct {
	// The maximum number of entries per page used for this query.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token for the next page. An empty string indicates that no more results are available.
	//
	// example:
	//
	// example-next-token
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0E5B3C2A-1D4F-4A6B-8C9D-7E1F2A3B4C5D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The list of environment agents. Bound tokens are not included.
	Satellites []*ListSatellitesResponseBodySatellites `json:"satellites,omitempty" xml:"satellites,omitempty" type:"Repeated"`
	// The total number of environment agents.
	//
	// example:
	//
	// 1
	Total *int64 `json:"total,omitempty" xml:"total,omitempty"`
}

func (s ListSatellitesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListSatellitesResponseBody) GoString() string {
	return s.String()
}

func (s *ListSatellitesResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListSatellitesResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListSatellitesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListSatellitesResponseBody) GetSatellites() []*ListSatellitesResponseBodySatellites {
	return s.Satellites
}

func (s *ListSatellitesResponseBody) GetTotal() *int64 {
	return s.Total
}

func (s *ListSatellitesResponseBody) SetMaxResults(v int32) *ListSatellitesResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListSatellitesResponseBody) SetNextToken(v string) *ListSatellitesResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListSatellitesResponseBody) SetRequestId(v string) *ListSatellitesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListSatellitesResponseBody) SetSatellites(v []*ListSatellitesResponseBodySatellites) *ListSatellitesResponseBody {
	s.Satellites = v
	return s
}

func (s *ListSatellitesResponseBody) SetTotal(v int64) *ListSatellitesResponseBody {
	s.Total = &v
	return s
}

func (s *ListSatellitesResponseBody) Validate() error {
	if s.Satellites != nil {
		for _, item := range s.Satellites {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListSatellitesResponseBodySatellites struct {
	// The creation time in ISO 8601 format (UTC), accurate to seconds.
	//
	// example:
	//
	// 2026-10-13T08:00:00Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The description of the environment agent. If not set, the value is an empty string.
	//
	// example:
	//
	// Environment agent in the production network
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The ID of the environment agent.
	//
	// example:
	//
	// sat-0123456789abcdef
	SatelliteId *string `json:"satelliteId,omitempty" xml:"satelliteId,omitempty"`
	// The name of the environment agent.
	//
	// example:
	//
	// prod-network
	SatelliteName *string `json:"satelliteName,omitempty" xml:"satelliteName,omitempty"`
	// The last update time in ISO 8601 format (UTC), accurate to seconds.
	//
	// example:
	//
	// 2026-10-13T08:00:00Z
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
}

func (s ListSatellitesResponseBodySatellites) String() string {
	return dara.Prettify(s)
}

func (s ListSatellitesResponseBodySatellites) GoString() string {
	return s.String()
}

func (s *ListSatellitesResponseBodySatellites) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListSatellitesResponseBodySatellites) GetDescription() *string {
	return s.Description
}

func (s *ListSatellitesResponseBodySatellites) GetSatelliteId() *string {
	return s.SatelliteId
}

func (s *ListSatellitesResponseBodySatellites) GetSatelliteName() *string {
	return s.SatelliteName
}

func (s *ListSatellitesResponseBodySatellites) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *ListSatellitesResponseBodySatellites) SetCreateTime(v string) *ListSatellitesResponseBodySatellites {
	s.CreateTime = &v
	return s
}

func (s *ListSatellitesResponseBodySatellites) SetDescription(v string) *ListSatellitesResponseBodySatellites {
	s.Description = &v
	return s
}

func (s *ListSatellitesResponseBodySatellites) SetSatelliteId(v string) *ListSatellitesResponseBodySatellites {
	s.SatelliteId = &v
	return s
}

func (s *ListSatellitesResponseBodySatellites) SetSatelliteName(v string) *ListSatellitesResponseBodySatellites {
	s.SatelliteName = &v
	return s
}

func (s *ListSatellitesResponseBodySatellites) SetUpdateTime(v string) *ListSatellitesResponseBodySatellites {
	s.UpdateTime = &v
	return s
}

func (s *ListSatellitesResponseBodySatellites) Validate() error {
	return dara.Validate(s)
}

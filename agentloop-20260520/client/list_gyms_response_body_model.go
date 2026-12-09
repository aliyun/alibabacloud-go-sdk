// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGymsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetGyms(v []*Gym) *ListGymsResponseBody
	GetGyms() []*Gym
	SetMaxResults(v int32) *ListGymsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListGymsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListGymsResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListGymsResponseBody
	GetTotalCount() *int32
}

type ListGymsResponseBody struct {
	// The basic information about the training gyms on the current page. Deep-level fields such as params and result in config, assets, and actions are omitted.
	Gyms []*Gym `json:"gyms,omitempty" xml:"gyms,omitempty" type:"Repeated"`
	// The maximum number of items per page used in the current query.
	//
	// example:
	//
	// 50
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token for the next page. A valid value is returned only when more matching results exist.
	//
	// example:
	//
	// MTIzNDU2Nzg5MA==
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 9ACFB10A-1B2C-4D4E-8F6A-7B8C9D0E1F2A
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The total number of training gyms that meet all filter conditions.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListGymsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListGymsResponseBody) GoString() string {
	return s.String()
}

func (s *ListGymsResponseBody) GetGyms() []*Gym {
	return s.Gyms
}

func (s *ListGymsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListGymsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListGymsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListGymsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListGymsResponseBody) SetGyms(v []*Gym) *ListGymsResponseBody {
	s.Gyms = v
	return s
}

func (s *ListGymsResponseBody) SetMaxResults(v int32) *ListGymsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListGymsResponseBody) SetNextToken(v string) *ListGymsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListGymsResponseBody) SetRequestId(v string) *ListGymsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListGymsResponseBody) SetTotalCount(v int32) *ListGymsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListGymsResponseBody) Validate() error {
	if s.Gyms != nil {
		for _, item := range s.Gyms {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

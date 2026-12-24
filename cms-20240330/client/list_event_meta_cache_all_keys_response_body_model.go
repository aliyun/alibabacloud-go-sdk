// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEventMetaCacheAllKeysResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListEventMetaCacheAllKeysDataResult) *ListEventMetaCacheAllKeysResponseBody
	GetData() *ListEventMetaCacheAllKeysDataResult
	SetMaxResults(v int32) *ListEventMetaCacheAllKeysResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListEventMetaCacheAllKeysResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListEventMetaCacheAllKeysResponseBody
	GetRequestId() *string
}

type ListEventMetaCacheAllKeysResponseBody struct {
	// The lists of keys grouped by field type.
	Data *ListEventMetaCacheAllKeysDataResult `json:"data,omitempty" xml:"data,omitempty"`
	// The actual maximum number of cache keys applied to each type in the current query.
	//
	// example:
	//
	// 100
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// This operation returns only the first batch of results for each type. The pagination token is empty.
	//
	// example:
	//
	// 10
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 452faed9-ab3b-4340-8a92-bc7d9b98f17a
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ListEventMetaCacheAllKeysResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListEventMetaCacheAllKeysResponseBody) GoString() string {
	return s.String()
}

func (s *ListEventMetaCacheAllKeysResponseBody) GetData() *ListEventMetaCacheAllKeysDataResult {
	return s.Data
}

func (s *ListEventMetaCacheAllKeysResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListEventMetaCacheAllKeysResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListEventMetaCacheAllKeysResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListEventMetaCacheAllKeysResponseBody) SetData(v *ListEventMetaCacheAllKeysDataResult) *ListEventMetaCacheAllKeysResponseBody {
	s.Data = v
	return s
}

func (s *ListEventMetaCacheAllKeysResponseBody) SetMaxResults(v int32) *ListEventMetaCacheAllKeysResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListEventMetaCacheAllKeysResponseBody) SetNextToken(v string) *ListEventMetaCacheAllKeysResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListEventMetaCacheAllKeysResponseBody) SetRequestId(v string) *ListEventMetaCacheAllKeysResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListEventMetaCacheAllKeysResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

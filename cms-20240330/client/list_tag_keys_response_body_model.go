// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTagKeysResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetKeys(v []*ListTagKeysResponseBodyKeys) *ListTagKeysResponseBody
	GetKeys() []*ListTagKeysResponseBodyKeys
	SetMaxResults(v int32) *ListTagKeysResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListTagKeysResponseBody
	GetNextToken() *string
}

type ListTagKeysResponseBody struct {
	// The list of tag key information.
	Keys []*ListTagKeysResponseBodyKeys `json:"keys,omitempty" xml:"keys,omitempty" type:"Repeated"`
	// The maximum number of results returned per page for the current query.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The pagination token for the next page. Use this value as the nextToken in subsequent requests. An empty string indicates that no more results are available.
	//
	// example:
	//
	// EzhdgqfM8RY7YIWqz_QZPmOIrdL3HEFmi7DV-h9EaY6z2P0iR2yRttsAJUpvlLne
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
}

func (s ListTagKeysResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListTagKeysResponseBody) GoString() string {
	return s.String()
}

func (s *ListTagKeysResponseBody) GetKeys() []*ListTagKeysResponseBodyKeys {
	return s.Keys
}

func (s *ListTagKeysResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListTagKeysResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListTagKeysResponseBody) SetKeys(v []*ListTagKeysResponseBodyKeys) *ListTagKeysResponseBody {
	s.Keys = v
	return s
}

func (s *ListTagKeysResponseBody) SetMaxResults(v int32) *ListTagKeysResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListTagKeysResponseBody) SetNextToken(v string) *ListTagKeysResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListTagKeysResponseBody) Validate() error {
	if s.Keys != nil {
		for _, item := range s.Keys {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListTagKeysResponseBodyKeys struct {
	// The tag category. Valid values: custom (custom tags) and system (system tags).
	//
	// example:
	//
	// custom
	Category *string `json:"category,omitempty" xml:"category,omitempty"`
	// The tag key.
	//
	// example:
	//
	// env
	Key *string `json:"key,omitempty" xml:"key,omitempty"`
}

func (s ListTagKeysResponseBodyKeys) String() string {
	return dara.Prettify(s)
}

func (s ListTagKeysResponseBodyKeys) GoString() string {
	return s.String()
}

func (s *ListTagKeysResponseBodyKeys) GetCategory() *string {
	return s.Category
}

func (s *ListTagKeysResponseBodyKeys) GetKey() *string {
	return s.Key
}

func (s *ListTagKeysResponseBodyKeys) SetCategory(v string) *ListTagKeysResponseBodyKeys {
	s.Category = &v
	return s
}

func (s *ListTagKeysResponseBodyKeys) SetKey(v string) *ListTagKeysResponseBodyKeys {
	s.Key = &v
	return s
}

func (s *ListTagKeysResponseBodyKeys) Validate() error {
	return dara.Validate(s)
}

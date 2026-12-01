// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMediaLiveChannelsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetKeyword(v string) *ListMediaLiveChannelsRequest
	GetKeyword() *string
	SetMaxResults(v int32) *ListMediaLiveChannelsRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListMediaLiveChannelsRequest
	GetNextToken() *string
	SetSkip(v int32) *ListMediaLiveChannelsRequest
	GetSkip() *int32
	SetSortOrder(v string) *ListMediaLiveChannelsRequest
	GetSortOrder() *string
	SetStates(v string) *ListMediaLiveChannelsRequest
	GetStates() *string
}

type ListMediaLiveChannelsRequest struct {
	// The keyword for the query. Fuzzy match is supported for channel IDs and names.
	//
	// example:
	//
	// 123
	Keyword *string `json:"Keyword,omitempty" xml:"Keyword,omitempty"`
	// The number of rows per page for paging in a paged query. Maximum value: 100.
	//
	// Default value:
	//
	// - If the Settings are not specified or the specified value is less than 10, the default value is 10.
	//
	// - If the specified value in the Settings is greater than 100, the default value is 100.
	//
	// example:
	//
	// 10
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The query token. Set the value to the NextToken value returned by the previous API call.
	//
	// example:
	//
	// caeba0bbb2be03f84eb48b699f0a4883
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The number of entries to skip for a paged query.
	//
	// If the number of skipped entries exceeds the total number of matched entries, an empty list is returned.
	//
	// example:
	//
	// 20
	Skip *int32 `json:"Skip,omitempty" xml:"Skip,omitempty"`
	// Specifies the collation for sorting channels by creation time. Default value: asc. Valid values:
	//
	// - desc: Descending order.
	//
	// - asc: Ascending order.
	//
	// example:
	//
	// desc
	SortOrder *string `json:"SortOrder,omitempty" xml:"SortOrder,omitempty"`
	// The channel states to query. You can specify multiple states in a JSON array, separated by commas (,).
	//
	// example:
	//
	// ["IDLE","RUNNING"]
	States *string `json:"States,omitempty" xml:"States,omitempty"`
}

func (s ListMediaLiveChannelsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListMediaLiveChannelsRequest) GoString() string {
	return s.String()
}

func (s *ListMediaLiveChannelsRequest) GetKeyword() *string {
	return s.Keyword
}

func (s *ListMediaLiveChannelsRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListMediaLiveChannelsRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListMediaLiveChannelsRequest) GetSkip() *int32 {
	return s.Skip
}

func (s *ListMediaLiveChannelsRequest) GetSortOrder() *string {
	return s.SortOrder
}

func (s *ListMediaLiveChannelsRequest) GetStates() *string {
	return s.States
}

func (s *ListMediaLiveChannelsRequest) SetKeyword(v string) *ListMediaLiveChannelsRequest {
	s.Keyword = &v
	return s
}

func (s *ListMediaLiveChannelsRequest) SetMaxResults(v int32) *ListMediaLiveChannelsRequest {
	s.MaxResults = &v
	return s
}

func (s *ListMediaLiveChannelsRequest) SetNextToken(v string) *ListMediaLiveChannelsRequest {
	s.NextToken = &v
	return s
}

func (s *ListMediaLiveChannelsRequest) SetSkip(v int32) *ListMediaLiveChannelsRequest {
	s.Skip = &v
	return s
}

func (s *ListMediaLiveChannelsRequest) SetSortOrder(v string) *ListMediaLiveChannelsRequest {
	s.SortOrder = &v
	return s
}

func (s *ListMediaLiveChannelsRequest) SetStates(v string) *ListMediaLiveChannelsRequest {
	s.States = &v
	return s
}

func (s *ListMediaLiveChannelsRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFeedbackRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *ListFeedbackRequest
	GetCurrentPage() *int32
	SetLang(v string) *ListFeedbackRequest
	GetLang() *string
	SetMaxResults(v int32) *ListFeedbackRequest
	GetMaxResults() *int32
	SetNextToken(v string) *ListFeedbackRequest
	GetNextToken() *string
	SetReadStatus(v int32) *ListFeedbackRequest
	GetReadStatus() *int32
	SetUseNextToken(v bool) *ListFeedbackRequest
	GetUseNextToken() *bool
}

type ListFeedbackRequest struct {
	// The number of the current page displayed in a paged query. When using paging, if no Settings are specified, page 1 is displayed by default.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The language of the request and response. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The number of entries to return per page in a paginated query. Valid values: 1 to 100. Default value: 10.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token that specifies the position from which to start reading. If you leave this parameter empty, the query starts from the beginning.
	//
	// > You do not need to specify this parameter in the first call. The response includes the NextToken value for the second call. Each subsequent response includes the NextToken value for the next call.
	//
	// example:
	//
	// AAAAAV3MpHK1AP0pfERHZN5pu6k+AtdhNE3kgQEK36GujZ5on+tWdc+4WoaoMP/kUNxxxx
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// Specifies whether the ticket is read. Valid values:
	//
	// - **1**: Unread.
	//
	// - **2**: Read.
	//
	// example:
	//
	// 1
	ReadStatus *int32 `json:"ReadStatus,omitempty" xml:"ReadStatus,omitempty"`
	// Specifies whether to use the NextToken method to retrieve the feedback ticket list. Default value: **false**. Valid values:
	//
	// - **true**: Use the NextToken method.
	//
	// - **false**: Do not use the NextToken method.
	//
	// > If **UseNextToken*	- is set to **true*	- and **CurrentPage*	- is not empty, the NextToken method is used.
	//
	// example:
	//
	// false
	UseNextToken *bool `json:"UseNextToken,omitempty" xml:"UseNextToken,omitempty"`
}

func (s ListFeedbackRequest) String() string {
	return dara.Prettify(s)
}

func (s ListFeedbackRequest) GoString() string {
	return s.String()
}

func (s *ListFeedbackRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListFeedbackRequest) GetLang() *string {
	return s.Lang
}

func (s *ListFeedbackRequest) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListFeedbackRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *ListFeedbackRequest) GetReadStatus() *int32 {
	return s.ReadStatus
}

func (s *ListFeedbackRequest) GetUseNextToken() *bool {
	return s.UseNextToken
}

func (s *ListFeedbackRequest) SetCurrentPage(v int32) *ListFeedbackRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListFeedbackRequest) SetLang(v string) *ListFeedbackRequest {
	s.Lang = &v
	return s
}

func (s *ListFeedbackRequest) SetMaxResults(v int32) *ListFeedbackRequest {
	s.MaxResults = &v
	return s
}

func (s *ListFeedbackRequest) SetNextToken(v string) *ListFeedbackRequest {
	s.NextToken = &v
	return s
}

func (s *ListFeedbackRequest) SetReadStatus(v int32) *ListFeedbackRequest {
	s.ReadStatus = &v
	return s
}

func (s *ListFeedbackRequest) SetUseNextToken(v bool) *ListFeedbackRequest {
	s.UseNextToken = &v
	return s
}

func (s *ListFeedbackRequest) Validate() error {
	return dara.Validate(s)
}

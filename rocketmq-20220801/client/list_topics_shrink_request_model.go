// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTopicsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFilter(v string) *ListTopicsShrinkRequest
	GetFilter() *string
	SetMessageTypesShrink(v string) *ListTopicsShrinkRequest
	GetMessageTypesShrink() *string
	SetPageNumber(v int32) *ListTopicsShrinkRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListTopicsShrinkRequest
	GetPageSize() *int32
}

type ListTopicsShrinkRequest struct {
	// The filter condition for the query. If this parameter is not specified, all topics of the instance are queried.
	//
	// example:
	//
	// topic_test
	Filter *string `json:"filter,omitempty" xml:"filter,omitempty"`
	// The message types of the topics.
	MessageTypesShrink *string `json:"messageTypes,omitempty" xml:"messageTypes,omitempty"`
	// The page number of the returned results.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"pageNumber,omitempty" xml:"pageNumber,omitempty"`
	// The number of entries to return on each page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"pageSize,omitempty" xml:"pageSize,omitempty"`
}

func (s ListTopicsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTopicsShrinkRequest) GoString() string {
	return s.String()
}

func (s *ListTopicsShrinkRequest) GetFilter() *string {
	return s.Filter
}

func (s *ListTopicsShrinkRequest) GetMessageTypesShrink() *string {
	return s.MessageTypesShrink
}

func (s *ListTopicsShrinkRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListTopicsShrinkRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListTopicsShrinkRequest) SetFilter(v string) *ListTopicsShrinkRequest {
	s.Filter = &v
	return s
}

func (s *ListTopicsShrinkRequest) SetMessageTypesShrink(v string) *ListTopicsShrinkRequest {
	s.MessageTypesShrink = &v
	return s
}

func (s *ListTopicsShrinkRequest) SetPageNumber(v int32) *ListTopicsShrinkRequest {
	s.PageNumber = &v
	return s
}

func (s *ListTopicsShrinkRequest) SetPageSize(v int32) *ListTopicsShrinkRequest {
	s.PageSize = &v
	return s
}

func (s *ListTopicsShrinkRequest) Validate() error {
	return dara.Validate(s)
}

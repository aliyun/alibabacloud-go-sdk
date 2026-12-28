// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTopicsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetFilter(v string) *ListTopicsRequest
	GetFilter() *string
	SetMessageTypes(v []*string) *ListTopicsRequest
	GetMessageTypes() []*string
	SetPageNumber(v int32) *ListTopicsRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListTopicsRequest
	GetPageSize() *int32
}

type ListTopicsRequest struct {
	// The filter condition for the query. If this parameter is not specified, all topics of the instance are queried.
	//
	// example:
	//
	// topic_test
	Filter *string `json:"filter,omitempty" xml:"filter,omitempty"`
	// The message types of the topics.
	MessageTypes []*string `json:"messageTypes,omitempty" xml:"messageTypes,omitempty" type:"Repeated"`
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

func (s ListTopicsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTopicsRequest) GoString() string {
	return s.String()
}

func (s *ListTopicsRequest) GetFilter() *string {
	return s.Filter
}

func (s *ListTopicsRequest) GetMessageTypes() []*string {
	return s.MessageTypes
}

func (s *ListTopicsRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListTopicsRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListTopicsRequest) SetFilter(v string) *ListTopicsRequest {
	s.Filter = &v
	return s
}

func (s *ListTopicsRequest) SetMessageTypes(v []*string) *ListTopicsRequest {
	s.MessageTypes = v
	return s
}

func (s *ListTopicsRequest) SetPageNumber(v int32) *ListTopicsRequest {
	s.PageNumber = &v
	return s
}

func (s *ListTopicsRequest) SetPageSize(v int32) *ListTopicsRequest {
	s.PageSize = &v
	return s
}

func (s *ListTopicsRequest) Validate() error {
	return dara.Validate(s)
}

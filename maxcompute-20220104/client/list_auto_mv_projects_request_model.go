// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoMvProjectsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMarker(v string) *ListAutoMvProjectsRequest
	GetMarker() *string
	SetMaxItem(v int32) *ListAutoMvProjectsRequest
	GetMaxItem() *int32
	SetPrefix(v string) *ListAutoMvProjectsRequest
	GetPrefix() *string
}

type ListAutoMvProjectsRequest struct {
	// The pagination cursor. Use the marker returned from the previous page. You can omit this parameter for the first query.
	//
	// example:
	//
	// example_next_marker
	Marker *string `json:"marker,omitempty" xml:"marker,omitempty"`
	// The maximum number of projects to return on a single page. The value must be a positive integer. Default value: 10.
	//
	// example:
	//
	// 10
	MaxItem *int32 `json:"maxItem,omitempty" xml:"maxItem,omitempty"`
	// The project name prefix.
	//
	// example:
	//
	// example
	Prefix *string `json:"prefix,omitempty" xml:"prefix,omitempty"`
}

func (s ListAutoMvProjectsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListAutoMvProjectsRequest) GoString() string {
	return s.String()
}

func (s *ListAutoMvProjectsRequest) GetMarker() *string {
	return s.Marker
}

func (s *ListAutoMvProjectsRequest) GetMaxItem() *int32 {
	return s.MaxItem
}

func (s *ListAutoMvProjectsRequest) GetPrefix() *string {
	return s.Prefix
}

func (s *ListAutoMvProjectsRequest) SetMarker(v string) *ListAutoMvProjectsRequest {
	s.Marker = &v
	return s
}

func (s *ListAutoMvProjectsRequest) SetMaxItem(v int32) *ListAutoMvProjectsRequest {
	s.MaxItem = &v
	return s
}

func (s *ListAutoMvProjectsRequest) SetPrefix(v string) *ListAutoMvProjectsRequest {
	s.Prefix = &v
	return s
}

func (s *ListAutoMvProjectsRequest) Validate() error {
	return dara.Validate(s)
}

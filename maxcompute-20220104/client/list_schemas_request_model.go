// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSchemasRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMarker(v string) *ListSchemasRequest
	GetMarker() *string
	SetMaxItem(v int32) *ListSchemasRequest
	GetMaxItem() *int32
	SetPrefix(v string) *ListSchemasRequest
	GetPrefix() *string
}

type ListSchemasRequest struct {
	// The pagination cursor. Pass the marker from the previous response to query the next page.
	//
	// example:
	//
	// example_next_marker
	Marker *string `json:"marker,omitempty" xml:"marker,omitempty"`
	// The maximum number of entries to return per page. Default value: 10.
	//
	// example:
	//
	// 10
	MaxItem *int32 `json:"maxItem,omitempty" xml:"maxItem,omitempty"`
	// The prefix used to filter schema names.
	//
	// example:
	//
	// example
	Prefix *string `json:"prefix,omitempty" xml:"prefix,omitempty"`
}

func (s ListSchemasRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSchemasRequest) GoString() string {
	return s.String()
}

func (s *ListSchemasRequest) GetMarker() *string {
	return s.Marker
}

func (s *ListSchemasRequest) GetMaxItem() *int32 {
	return s.MaxItem
}

func (s *ListSchemasRequest) GetPrefix() *string {
	return s.Prefix
}

func (s *ListSchemasRequest) SetMarker(v string) *ListSchemasRequest {
	s.Marker = &v
	return s
}

func (s *ListSchemasRequest) SetMaxItem(v int32) *ListSchemasRequest {
	s.MaxItem = &v
	return s
}

func (s *ListSchemasRequest) SetPrefix(v string) *ListSchemasRequest {
	s.Prefix = &v
	return s
}

func (s *ListSchemasRequest) Validate() error {
	return dara.Validate(s)
}

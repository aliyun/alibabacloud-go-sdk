// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListImagesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMarker(v string) *ListImagesRequest
	GetMarker() *string
	SetMaxItem(v int32) *ListImagesRequest
	GetMaxItem() *int32
	SetPrefix(v string) *ListImagesRequest
	GetPrefix() *string
	SetType(v string) *ListImagesRequest
	GetType() *string
}

type ListImagesRequest struct {
	// The pagination cursor. Omit this parameter for the first query. For subsequent queries, use the marker returned from the previous page.
	//
	// example:
	//
	// example_next_marker
	Marker *string `json:"marker,omitempty" xml:"marker,omitempty"`
	// The maximum number of images to return in this query. The value must be a positive integer. Default value: 10.
	//
	// example:
	//
	// 10
	MaxItem *int32 `json:"maxItem,omitempty" xml:"maxItem,omitempty"`
	// The name prefix of the image.
	//
	// example:
	//
	// example
	Prefix *string `json:"prefix,omitempty" xml:"prefix,omitempty"`
	// The image type. Valid values: custom for custom images (default) and builtin for built-in images.
	//
	// example:
	//
	// custom
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListImagesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListImagesRequest) GoString() string {
	return s.String()
}

func (s *ListImagesRequest) GetMarker() *string {
	return s.Marker
}

func (s *ListImagesRequest) GetMaxItem() *int32 {
	return s.MaxItem
}

func (s *ListImagesRequest) GetPrefix() *string {
	return s.Prefix
}

func (s *ListImagesRequest) GetType() *string {
	return s.Type
}

func (s *ListImagesRequest) SetMarker(v string) *ListImagesRequest {
	s.Marker = &v
	return s
}

func (s *ListImagesRequest) SetMaxItem(v int32) *ListImagesRequest {
	s.MaxItem = &v
	return s
}

func (s *ListImagesRequest) SetPrefix(v string) *ListImagesRequest {
	s.Prefix = &v
	return s
}

func (s *ListImagesRequest) SetType(v string) *ListImagesRequest {
	s.Type = &v
	return s
}

func (s *ListImagesRequest) Validate() error {
	return dara.Validate(s)
}

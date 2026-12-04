// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTablePartitionsRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMarker(v string) *ListTablePartitionsRequest
	GetMarker() *string
	SetMaxItem(v int32) *ListTablePartitionsRequest
	GetMaxItem() *int32
	SetPartitionSpec(v string) *ListTablePartitionsRequest
	GetPartitionSpec() *string
	SetSchemaName(v string) *ListTablePartitionsRequest
	GetSchemaName() *string
}

type ListTablePartitionsRequest struct {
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
	// The partition specification.
	//
	// example:
	//
	// ds=20261101
	PartitionSpec *string `json:"partitionSpec,omitempty" xml:"partitionSpec,omitempty"`
	// The name of the target schema.
	//
	// example:
	//
	// example_schema
	SchemaName *string `json:"schemaName,omitempty" xml:"schemaName,omitempty"`
}

func (s ListTablePartitionsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListTablePartitionsRequest) GoString() string {
	return s.String()
}

func (s *ListTablePartitionsRequest) GetMarker() *string {
	return s.Marker
}

func (s *ListTablePartitionsRequest) GetMaxItem() *int32 {
	return s.MaxItem
}

func (s *ListTablePartitionsRequest) GetPartitionSpec() *string {
	return s.PartitionSpec
}

func (s *ListTablePartitionsRequest) GetSchemaName() *string {
	return s.SchemaName
}

func (s *ListTablePartitionsRequest) SetMarker(v string) *ListTablePartitionsRequest {
	s.Marker = &v
	return s
}

func (s *ListTablePartitionsRequest) SetMaxItem(v int32) *ListTablePartitionsRequest {
	s.MaxItem = &v
	return s
}

func (s *ListTablePartitionsRequest) SetPartitionSpec(v string) *ListTablePartitionsRequest {
	s.PartitionSpec = &v
	return s
}

func (s *ListTablePartitionsRequest) SetSchemaName(v string) *ListTablePartitionsRequest {
	s.SchemaName = &v
	return s
}

func (s *ListTablePartitionsRequest) Validate() error {
	return dara.Validate(s)
}

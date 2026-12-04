// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPreviewTableRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMaxItem(v int32) *PreviewTableRequest
	GetMaxItem() *int32
	SetSchemaName(v string) *PreviewTableRequest
	GetSchemaName() *string
}

type PreviewTableRequest struct {
	// The maximum number of rows to return for the preview. Default value: 10. The value cannot exceed the upper limit configured on the server.
	//
	// example:
	//
	// 10
	MaxItem *int32 `json:"maxItem,omitempty" xml:"maxItem,omitempty"`
	// The name of the target schema.
	//
	// example:
	//
	// example_schema
	SchemaName *string `json:"schemaName,omitempty" xml:"schemaName,omitempty"`
}

func (s PreviewTableRequest) String() string {
	return dara.Prettify(s)
}

func (s PreviewTableRequest) GoString() string {
	return s.String()
}

func (s *PreviewTableRequest) GetMaxItem() *int32 {
	return s.MaxItem
}

func (s *PreviewTableRequest) GetSchemaName() *string {
	return s.SchemaName
}

func (s *PreviewTableRequest) SetMaxItem(v int32) *PreviewTableRequest {
	s.MaxItem = &v
	return s
}

func (s *PreviewTableRequest) SetSchemaName(v string) *PreviewTableRequest {
	s.SchemaName = &v
	return s
}

func (s *PreviewTableRequest) Validate() error {
	return dara.Validate(s)
}

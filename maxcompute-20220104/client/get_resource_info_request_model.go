// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetResourceInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSchemaName(v string) *GetResourceInfoRequest
	GetSchemaName() *string
}

type GetResourceInfoRequest struct {
	// The name of the schema.
	//
	// example:
	//
	// example_schema
	SchemaName *string `json:"schemaName,omitempty" xml:"schemaName,omitempty"`
}

func (s GetResourceInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s GetResourceInfoRequest) GoString() string {
	return s.String()
}

func (s *GetResourceInfoRequest) GetSchemaName() *string {
	return s.SchemaName
}

func (s *GetResourceInfoRequest) SetSchemaName(v string) *GetResourceInfoRequest {
	s.SchemaName = &v
	return s
}

func (s *GetResourceInfoRequest) Validate() error {
	return dara.Validate(s)
}

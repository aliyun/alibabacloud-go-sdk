// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFunctionInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSchemaName(v string) *GetFunctionInfoRequest
	GetSchemaName() *string
}

type GetFunctionInfoRequest struct {
	// The name of the target schema.
	//
	// example:
	//
	// example_schema
	SchemaName *string `json:"schemaName,omitempty" xml:"schemaName,omitempty"`
}

func (s GetFunctionInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s GetFunctionInfoRequest) GoString() string {
	return s.String()
}

func (s *GetFunctionInfoRequest) GetSchemaName() *string {
	return s.SchemaName
}

func (s *GetFunctionInfoRequest) SetSchemaName(v string) *GetFunctionInfoRequest {
	s.SchemaName = &v
	return s
}

func (s *GetFunctionInfoRequest) Validate() error {
	return dara.Validate(s)
}

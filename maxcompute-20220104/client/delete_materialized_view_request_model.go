// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteMaterializedViewRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSchema(v string) *DeleteMaterializedViewRequest
	GetSchema() *string
}

type DeleteMaterializedViewRequest struct {
	// The name of the schema to which the materialized view belongs.
	//
	// example:
	//
	// default
	Schema *string `json:"schema,omitempty" xml:"schema,omitempty"`
}

func (s DeleteMaterializedViewRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteMaterializedViewRequest) GoString() string {
	return s.String()
}

func (s *DeleteMaterializedViewRequest) GetSchema() *string {
	return s.Schema
}

func (s *DeleteMaterializedViewRequest) SetSchema(v string) *DeleteMaterializedViewRequest {
	s.Schema = &v
	return s
}

func (s *DeleteMaterializedViewRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMaterializedViewRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSchema(v string) *GetMaterializedViewRequest
	GetSchema() *string
}

type GetMaterializedViewRequest struct {
	// The name of the schema to which the materialized view belongs.
	//
	// example:
	//
	// default
	Schema *string `json:"schema,omitempty" xml:"schema,omitempty"`
}

func (s GetMaterializedViewRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMaterializedViewRequest) GoString() string {
	return s.String()
}

func (s *GetMaterializedViewRequest) GetSchema() *string {
	return s.Schema
}

func (s *GetMaterializedViewRequest) SetSchema(v string) *GetMaterializedViewRequest {
	s.Schema = &v
	return s
}

func (s *GetMaterializedViewRequest) Validate() error {
	return dara.Validate(s)
}

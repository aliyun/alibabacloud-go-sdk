// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateMaterializedViewRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *CreateMaterializedViewRequest
	GetBody() *string
	SetSchema(v string) *CreateMaterializedViewRequest
	GetSchema() *string
}

type CreateMaterializedViewRequest struct {
	// The JSON request body. name is the name of the new view, and id is the recommendation identifier. You can specify lifeCycle in days, refreshIntervalMin in minutes, or refreshCron as a cron expression.
	//
	// example:
	//
	// {"name":"mv_sales_daily","id":"a7b1d9e0f43c25a8","lifeCycle":"30","refreshIntervalMin":"60"}
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
	// The name of the schema to which the materialized view belongs.
	//
	// example:
	//
	// default
	Schema *string `json:"schema,omitempty" xml:"schema,omitempty"`
}

func (s CreateMaterializedViewRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateMaterializedViewRequest) GoString() string {
	return s.String()
}

func (s *CreateMaterializedViewRequest) GetBody() *string {
	return s.Body
}

func (s *CreateMaterializedViewRequest) GetSchema() *string {
	return s.Schema
}

func (s *CreateMaterializedViewRequest) SetBody(v string) *CreateMaterializedViewRequest {
	s.Body = &v
	return s
}

func (s *CreateMaterializedViewRequest) SetSchema(v string) *CreateMaterializedViewRequest {
	s.Schema = &v
	return s
}

func (s *CreateMaterializedViewRequest) Validate() error {
	return dara.Validate(s)
}

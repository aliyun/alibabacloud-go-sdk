// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPeriodicTaskRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSchema(v string) *GetPeriodicTaskRequest
	GetSchema() *string
}

type GetPeriodicTaskRequest struct {
	Schema *string `json:"schema,omitempty" xml:"schema,omitempty"`
}

func (s GetPeriodicTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s GetPeriodicTaskRequest) GoString() string {
	return s.String()
}

func (s *GetPeriodicTaskRequest) GetSchema() *string {
	return s.Schema
}

func (s *GetPeriodicTaskRequest) SetSchema(v string) *GetPeriodicTaskRequest {
	s.Schema = &v
	return s
}

func (s *GetPeriodicTaskRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoMvDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSchema(v string) *GetAutoMvDetailRequest
	GetSchema() *string
}

type GetAutoMvDetailRequest struct {
	// The schema to which the view belongs. Default value: default. This parameter is not used for filtering because the current detail query matches by project and name.
	//
	// example:
	//
	// default
	Schema *string `json:"schema,omitempty" xml:"schema,omitempty"`
}

func (s GetAutoMvDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAutoMvDetailRequest) GoString() string {
	return s.String()
}

func (s *GetAutoMvDetailRequest) GetSchema() *string {
	return s.Schema
}

func (s *GetAutoMvDetailRequest) SetSchema(v string) *GetAutoMvDetailRequest {
	s.Schema = &v
	return s
}

func (s *GetAutoMvDetailRequest) Validate() error {
	return dara.Validate(s)
}

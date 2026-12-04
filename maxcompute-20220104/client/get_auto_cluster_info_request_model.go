// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoClusterInfoRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSchema(v string) *GetAutoClusterInfoRequest
	GetSchema() *string
	SetSinceCreated(v bool) *GetAutoClusterInfoRequest
	GetSinceCreated() *bool
}

type GetAutoClusterInfoRequest struct {
	// The name of the schema to which the table belongs.
	//
	// example:
	//
	// sales
	Schema *string `json:"schema,omitempty" xml:"schema,omitempty"`
	// The scope of benefit statistics. A value of false indicates that the daily benefits from the latest batch of data are retrieved. A value of true indicates that the cumulative benefits after clustering is applied are calculated. Default value: false.
	//
	// example:
	//
	// false
	SinceCreated *bool `json:"sinceCreated,omitempty" xml:"sinceCreated,omitempty"`
}

func (s GetAutoClusterInfoRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterInfoRequest) GoString() string {
	return s.String()
}

func (s *GetAutoClusterInfoRequest) GetSchema() *string {
	return s.Schema
}

func (s *GetAutoClusterInfoRequest) GetSinceCreated() *bool {
	return s.SinceCreated
}

func (s *GetAutoClusterInfoRequest) SetSchema(v string) *GetAutoClusterInfoRequest {
	s.Schema = &v
	return s
}

func (s *GetAutoClusterInfoRequest) SetSinceCreated(v bool) *GetAutoClusterInfoRequest {
	s.SinceCreated = &v
	return s
}

func (s *GetAutoClusterInfoRequest) Validate() error {
	return dara.Validate(s)
}

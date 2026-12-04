// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iApplyAutoClusterRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDate(v string) *ApplyAutoClusterRequest
	GetDate() *string
	SetSchema(v string) *ApplyAutoClusterRequest
	GetSchema() *string
}

type ApplyAutoClusterRequest struct {
	// The date of the analysis batch used to find the suggestions to be applied. The format is yyyyMMdd.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20251123
	Date *string `json:"date,omitempty" xml:"date,omitempty"`
	// The name of the schema to which the table belongs.
	//
	// example:
	//
	// sales
	Schema *string `json:"schema,omitempty" xml:"schema,omitempty"`
}

func (s ApplyAutoClusterRequest) String() string {
	return dara.Prettify(s)
}

func (s ApplyAutoClusterRequest) GoString() string {
	return s.String()
}

func (s *ApplyAutoClusterRequest) GetDate() *string {
	return s.Date
}

func (s *ApplyAutoClusterRequest) GetSchema() *string {
	return s.Schema
}

func (s *ApplyAutoClusterRequest) SetDate(v string) *ApplyAutoClusterRequest {
	s.Date = &v
	return s
}

func (s *ApplyAutoClusterRequest) SetSchema(v string) *ApplyAutoClusterRequest {
	s.Schema = &v
	return s
}

func (s *ApplyAutoClusterRequest) Validate() error {
	return dara.Validate(s)
}

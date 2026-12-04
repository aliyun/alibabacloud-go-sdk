// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoClusterSuggestionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDate(v string) *GetAutoClusterSuggestionRequest
	GetDate() *string
	SetSchema(v string) *GetAutoClusterSuggestionRequest
	GetSchema() *string
}

type GetAutoClusterSuggestionRequest struct {
	// The date of the analysis batch in the yyyyMMdd format. If this parameter is not specified, the latest batch of the corresponding dataset is used.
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

func (s GetAutoClusterSuggestionRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterSuggestionRequest) GoString() string {
	return s.String()
}

func (s *GetAutoClusterSuggestionRequest) GetDate() *string {
	return s.Date
}

func (s *GetAutoClusterSuggestionRequest) GetSchema() *string {
	return s.Schema
}

func (s *GetAutoClusterSuggestionRequest) SetDate(v string) *GetAutoClusterSuggestionRequest {
	s.Date = &v
	return s
}

func (s *GetAutoClusterSuggestionRequest) SetSchema(v string) *GetAutoClusterSuggestionRequest {
	s.Schema = &v
	return s
}

func (s *GetAutoClusterSuggestionRequest) Validate() error {
	return dara.Validate(s)
}

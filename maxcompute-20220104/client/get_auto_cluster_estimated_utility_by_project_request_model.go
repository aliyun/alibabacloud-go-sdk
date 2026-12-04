// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoClusterEstimatedUtilityByProjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDate(v string) *GetAutoClusterEstimatedUtilityByProjectRequest
	GetDate() *string
	SetSchema(v string) *GetAutoClusterEstimatedUtilityByProjectRequest
	GetSchema() *string
	SetTable(v string) *GetAutoClusterEstimatedUtilityByProjectRequest
	GetTable() *string
}

type GetAutoClusterEstimatedUtilityByProjectRequest struct {
	// The date of the analysis batch, in the yyyyMMdd format. If this parameter is not specified, the latest batch of the corresponding dataset is used.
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
	// The name of the MaxCompute table.
	//
	// example:
	//
	// order_detail
	Table *string `json:"table,omitempty" xml:"table,omitempty"`
}

func (s GetAutoClusterEstimatedUtilityByProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterEstimatedUtilityByProjectRequest) GoString() string {
	return s.String()
}

func (s *GetAutoClusterEstimatedUtilityByProjectRequest) GetDate() *string {
	return s.Date
}

func (s *GetAutoClusterEstimatedUtilityByProjectRequest) GetSchema() *string {
	return s.Schema
}

func (s *GetAutoClusterEstimatedUtilityByProjectRequest) GetTable() *string {
	return s.Table
}

func (s *GetAutoClusterEstimatedUtilityByProjectRequest) SetDate(v string) *GetAutoClusterEstimatedUtilityByProjectRequest {
	s.Date = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityByProjectRequest) SetSchema(v string) *GetAutoClusterEstimatedUtilityByProjectRequest {
	s.Schema = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityByProjectRequest) SetTable(v string) *GetAutoClusterEstimatedUtilityByProjectRequest {
	s.Table = &v
	return s
}

func (s *GetAutoClusterEstimatedUtilityByProjectRequest) Validate() error {
	return dara.Validate(s)
}

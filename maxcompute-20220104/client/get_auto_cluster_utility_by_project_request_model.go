// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoClusterUtilityByProjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSchema(v string) *GetAutoClusterUtilityByProjectRequest
	GetSchema() *string
	SetSinceCreated(v bool) *GetAutoClusterUtilityByProjectRequest
	GetSinceCreated() *bool
	SetTable(v string) *GetAutoClusterUtilityByProjectRequest
	GetTable() *string
}

type GetAutoClusterUtilityByProjectRequest struct {
	// The name of the schema to which the table belongs.
	//
	// example:
	//
	// sales
	Schema *string `json:"schema,omitempty" xml:"schema,omitempty"`
	// Specifies the scope of benefit statistics. A value of false specifies that the daily benefits from the latest batch of data are retrieved. A value of true specifies that the cumulative benefits after auto-clustering is applied are calculated. Default value: false.
	SinceCreated *bool `json:"sinceCreated,omitempty" xml:"sinceCreated,omitempty"`
	// The name of the MaxCompute table.
	//
	// example:
	//
	// order_detail
	Table *string `json:"table,omitempty" xml:"table,omitempty"`
}

func (s GetAutoClusterUtilityByProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterUtilityByProjectRequest) GoString() string {
	return s.String()
}

func (s *GetAutoClusterUtilityByProjectRequest) GetSchema() *string {
	return s.Schema
}

func (s *GetAutoClusterUtilityByProjectRequest) GetSinceCreated() *bool {
	return s.SinceCreated
}

func (s *GetAutoClusterUtilityByProjectRequest) GetTable() *string {
	return s.Table
}

func (s *GetAutoClusterUtilityByProjectRequest) SetSchema(v string) *GetAutoClusterUtilityByProjectRequest {
	s.Schema = &v
	return s
}

func (s *GetAutoClusterUtilityByProjectRequest) SetSinceCreated(v bool) *GetAutoClusterUtilityByProjectRequest {
	s.SinceCreated = &v
	return s
}

func (s *GetAutoClusterUtilityByProjectRequest) SetTable(v string) *GetAutoClusterUtilityByProjectRequest {
	s.Table = &v
	return s
}

func (s *GetAutoClusterUtilityByProjectRequest) Validate() error {
	return dara.Validate(s)
}

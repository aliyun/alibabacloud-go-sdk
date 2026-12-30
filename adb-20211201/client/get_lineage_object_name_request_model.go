// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLineageObjectNameRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCatalog(v string) *GetLineageObjectNameRequest
	GetCatalog() *string
	SetColumn(v string) *GetLineageObjectNameRequest
	GetColumn() *string
	SetDBClusterId(v string) *GetLineageObjectNameRequest
	GetDBClusterId() *string
	SetRegionId(v string) *GetLineageObjectNameRequest
	GetRegionId() *string
	SetSchema(v string) *GetLineageObjectNameRequest
	GetSchema() *string
	SetTable(v string) *GetLineageObjectNameRequest
	GetTable() *string
}

type GetLineageObjectNameRequest struct {
	// The name of the catalog to which the object belongs. Default value: adb.
	//
	// example:
	//
	// adb
	Catalog *string `json:"Catalog,omitempty" xml:"Catalog,omitempty"`
	// The name of the column. If specified, the physical identifier of the column is queried. If omitted, the physical identifier of the table or view is queried.
	//
	// example:
	//
	// order_id
	Column *string `json:"Column,omitempty" xml:"Column,omitempty"`
	// The ID of the AnalyticDB for MySQL Data Lakehouse Edition cluster for which you want to query lineage information.
	//
	// This parameter is required.
	//
	// example:
	//
	// amv-bp1d8lbdj22rx****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The ID of the region where the target cluster is deployed. You can call the DescribeRegions operation to query supported regions.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The name of the database where the table or view resides.
	//
	// This parameter is required.
	//
	// example:
	//
	// sales
	Schema *string `json:"Schema,omitempty" xml:"Schema,omitempty"`
	// The name of the table or view.
	//
	// This parameter is required.
	//
	// example:
	//
	// orders
	Table *string `json:"Table,omitempty" xml:"Table,omitempty"`
}

func (s GetLineageObjectNameRequest) String() string {
	return dara.Prettify(s)
}

func (s GetLineageObjectNameRequest) GoString() string {
	return s.String()
}

func (s *GetLineageObjectNameRequest) GetCatalog() *string {
	return s.Catalog
}

func (s *GetLineageObjectNameRequest) GetColumn() *string {
	return s.Column
}

func (s *GetLineageObjectNameRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *GetLineageObjectNameRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetLineageObjectNameRequest) GetSchema() *string {
	return s.Schema
}

func (s *GetLineageObjectNameRequest) GetTable() *string {
	return s.Table
}

func (s *GetLineageObjectNameRequest) SetCatalog(v string) *GetLineageObjectNameRequest {
	s.Catalog = &v
	return s
}

func (s *GetLineageObjectNameRequest) SetColumn(v string) *GetLineageObjectNameRequest {
	s.Column = &v
	return s
}

func (s *GetLineageObjectNameRequest) SetDBClusterId(v string) *GetLineageObjectNameRequest {
	s.DBClusterId = &v
	return s
}

func (s *GetLineageObjectNameRequest) SetRegionId(v string) *GetLineageObjectNameRequest {
	s.RegionId = &v
	return s
}

func (s *GetLineageObjectNameRequest) SetSchema(v string) *GetLineageObjectNameRequest {
	s.Schema = &v
	return s
}

func (s *GetLineageObjectNameRequest) SetTable(v string) *GetLineageObjectNameRequest {
	s.Table = &v
	return s
}

func (s *GetLineageObjectNameRequest) Validate() error {
	return dara.Validate(s)
}

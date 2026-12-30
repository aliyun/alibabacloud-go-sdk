// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLineageLogicalObjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *GetLineageLogicalObjectRequest
	GetDBClusterId() *string
	SetObjectName(v string) *GetLineageLogicalObjectRequest
	GetObjectName() *string
	SetRegionId(v string) *GetLineageLogicalObjectRequest
	GetRegionId() *string
}

type GetLineageLogicalObjectRequest struct {
	// The ID of the AnalyticDB for MySQL Data Lakehouse Edition cluster for which you want to query lineage information.
	//
	// This parameter is required.
	//
	// example:
	//
	// amv-bp1d8lbdj22rx****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The canonical physical identifier of the lineage object. You can call the GetLineageObjectName operation to obtain this identifier.
	//
	// This parameter is required.
	//
	// example:
	//
	// TABLE_COLUMN.adb.123456.col_1
	ObjectName *string `json:"ObjectName,omitempty" xml:"ObjectName,omitempty"`
	// The ID of the region where the cluster is deployed. You can call the DescribeRegions operation to query supported regions.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s GetLineageLogicalObjectRequest) String() string {
	return dara.Prettify(s)
}

func (s GetLineageLogicalObjectRequest) GoString() string {
	return s.String()
}

func (s *GetLineageLogicalObjectRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *GetLineageLogicalObjectRequest) GetObjectName() *string {
	return s.ObjectName
}

func (s *GetLineageLogicalObjectRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetLineageLogicalObjectRequest) SetDBClusterId(v string) *GetLineageLogicalObjectRequest {
	s.DBClusterId = &v
	return s
}

func (s *GetLineageLogicalObjectRequest) SetObjectName(v string) *GetLineageLogicalObjectRequest {
	s.ObjectName = &v
	return s
}

func (s *GetLineageLogicalObjectRequest) SetRegionId(v string) *GetLineageLogicalObjectRequest {
	s.RegionId = &v
	return s
}

func (s *GetLineageLogicalObjectRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEdgeEvidenceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAfterProcessId(v string) *ListEdgeEvidenceRequest
	GetAfterProcessId() *string
	SetDBClusterId(v string) *ListEdgeEvidenceRequest
	GetDBClusterId() *string
	SetPageSize(v int32) *ListEdgeEvidenceRequest
	GetPageSize() *int32
	SetRegionId(v string) *ListEdgeEvidenceRequest
	GetRegionId() *string
	SetSourceObjectName(v string) *ListEdgeEvidenceRequest
	GetSourceObjectName() *string
	SetTargetObjectName(v string) *ListEdgeEvidenceRequest
	GetTargetObjectName() *string
}

type ListEdgeEvidenceRequest struct {
	// The pagination cursor. Do not specify this parameter for the first query. For subsequent queries, specify the NextProcessId returned from the previous page. The result does not include the evidence corresponding to the cursor.
	//
	// example:
	//
	// 202608061300000000
	AfterProcessId *string `json:"AfterProcessId,omitempty" xml:"AfterProcessId,omitempty"`
	// The ID of the AnalyticDB for MySQL Data Lakehouse Edition cluster for which you want to query lineage information.
	//
	// This parameter is required.
	//
	// example:
	//
	// amv-bp1d8lbdj22rx****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The maximum number of evidence records to return per page. Valid values: 1 to 100. Default value: 20.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the region where the target cluster resides. You can call DescribeRegions to query supported regions.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
	// The canonical physical identifier of the source object. Use the SourceObjectName and TargetObjectName of the same relationship returned by GetLineageEdges.
	//
	// This parameter is required.
	//
	// example:
	//
	// TABLE.adb.123456
	SourceObjectName *string `json:"SourceObjectName,omitempty" xml:"SourceObjectName,omitempty"`
	// The canonical physical identifier of the target object. The source object points to the target object. Keep the direction consistent when you query the lineage.
	//
	// This parameter is required.
	//
	// example:
	//
	// TABLE.adb.654321
	TargetObjectName *string `json:"TargetObjectName,omitempty" xml:"TargetObjectName,omitempty"`
}

func (s ListEdgeEvidenceRequest) String() string {
	return dara.Prettify(s)
}

func (s ListEdgeEvidenceRequest) GoString() string {
	return s.String()
}

func (s *ListEdgeEvidenceRequest) GetAfterProcessId() *string {
	return s.AfterProcessId
}

func (s *ListEdgeEvidenceRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *ListEdgeEvidenceRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListEdgeEvidenceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ListEdgeEvidenceRequest) GetSourceObjectName() *string {
	return s.SourceObjectName
}

func (s *ListEdgeEvidenceRequest) GetTargetObjectName() *string {
	return s.TargetObjectName
}

func (s *ListEdgeEvidenceRequest) SetAfterProcessId(v string) *ListEdgeEvidenceRequest {
	s.AfterProcessId = &v
	return s
}

func (s *ListEdgeEvidenceRequest) SetDBClusterId(v string) *ListEdgeEvidenceRequest {
	s.DBClusterId = &v
	return s
}

func (s *ListEdgeEvidenceRequest) SetPageSize(v int32) *ListEdgeEvidenceRequest {
	s.PageSize = &v
	return s
}

func (s *ListEdgeEvidenceRequest) SetRegionId(v string) *ListEdgeEvidenceRequest {
	s.RegionId = &v
	return s
}

func (s *ListEdgeEvidenceRequest) SetSourceObjectName(v string) *ListEdgeEvidenceRequest {
	s.SourceObjectName = &v
	return s
}

func (s *ListEdgeEvidenceRequest) SetTargetObjectName(v string) *ListEdgeEvidenceRequest {
	s.TargetObjectName = &v
	return s
}

func (s *ListEdgeEvidenceRequest) Validate() error {
	return dara.Validate(s)
}

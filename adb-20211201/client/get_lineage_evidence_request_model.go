// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetLineageEvidenceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBClusterId(v string) *GetLineageEvidenceRequest
	GetDBClusterId() *string
	SetProcessId(v string) *GetLineageEvidenceRequest
	GetProcessId() *string
	SetRegionId(v string) *GetLineageEvidenceRequest
	GetRegionId() *string
}

type GetLineageEvidenceRequest struct {
	// The ID of the AnalyticDB for MySQL Data Lakehouse Edition cluster for which you want to query lineage information.
	//
	// This parameter is required.
	//
	// example:
	//
	// amv-bp1d8lbdj22rx****
	DBClusterId *string `json:"DBClusterId,omitempty" xml:"DBClusterId,omitempty"`
	// The process ID of the lineage evidence. You can obtain this ID from the Items returned by ListEdgeEvidence.
	//
	// This parameter is required.
	//
	// example:
	//
	// 202608061234567890
	ProcessId *string `json:"ProcessId,omitempty" xml:"ProcessId,omitempty"`
	// The ID of the region where the target cluster is deployed. You can call the DescribeRegions operation to query supported regions.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s GetLineageEvidenceRequest) String() string {
	return dara.Prettify(s)
}

func (s GetLineageEvidenceRequest) GoString() string {
	return s.String()
}

func (s *GetLineageEvidenceRequest) GetDBClusterId() *string {
	return s.DBClusterId
}

func (s *GetLineageEvidenceRequest) GetProcessId() *string {
	return s.ProcessId
}

func (s *GetLineageEvidenceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetLineageEvidenceRequest) SetDBClusterId(v string) *GetLineageEvidenceRequest {
	s.DBClusterId = &v
	return s
}

func (s *GetLineageEvidenceRequest) SetProcessId(v string) *GetLineageEvidenceRequest {
	s.ProcessId = &v
	return s
}

func (s *GetLineageEvidenceRequest) SetRegionId(v string) *GetLineageEvidenceRequest {
	s.RegionId = &v
	return s
}

func (s *GetLineageEvidenceRequest) Validate() error {
	return dara.Validate(s)
}

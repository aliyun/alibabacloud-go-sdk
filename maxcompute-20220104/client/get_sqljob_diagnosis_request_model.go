// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSQLJobDiagnosisRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *GetSQLJobDiagnosisRequest
	GetInstanceId() *string
	SetJobInsightId(v string) *GetSQLJobDiagnosisRequest
	GetJobInsightId() *string
	SetProjectName(v string) *GetSQLJobDiagnosisRequest
	GetProjectName() *string
	SetRegion(v string) *GetSQLJobDiagnosisRequest
	GetRegion() *string
	SetTenantId(v string) *GetSQLJobDiagnosisRequest
	GetTenantId() *string
}

type GetSQLJobDiagnosisRequest struct {
	// The ID of the SQL job instance.
	//
	// example:
	//
	// 20250101000000000g0000000001
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The real-time diagnostic task ID. If omitted, both projectName and instanceId must be provided.
	//
	// example:
	//
	// 5f6db3ed-0331-30a1-b657-b64621d1eb15
	JobInsightId *string `json:"jobInsightId,omitempty" xml:"jobInsightId,omitempty"`
	// The name of the MaxCompute project to which the job instance belongs.
	//
	// example:
	//
	// demo_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The region ID. If omitted, the region where the current request is made is used.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The tenant ID. If omitted, the tenant to which the current request belongs is used.
	//
	// example:
	//
	// 1234567890123456
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s GetSQLJobDiagnosisRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSQLJobDiagnosisRequest) GoString() string {
	return s.String()
}

func (s *GetSQLJobDiagnosisRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *GetSQLJobDiagnosisRequest) GetJobInsightId() *string {
	return s.JobInsightId
}

func (s *GetSQLJobDiagnosisRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *GetSQLJobDiagnosisRequest) GetRegion() *string {
	return s.Region
}

func (s *GetSQLJobDiagnosisRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *GetSQLJobDiagnosisRequest) SetInstanceId(v string) *GetSQLJobDiagnosisRequest {
	s.InstanceId = &v
	return s
}

func (s *GetSQLJobDiagnosisRequest) SetJobInsightId(v string) *GetSQLJobDiagnosisRequest {
	s.JobInsightId = &v
	return s
}

func (s *GetSQLJobDiagnosisRequest) SetProjectName(v string) *GetSQLJobDiagnosisRequest {
	s.ProjectName = &v
	return s
}

func (s *GetSQLJobDiagnosisRequest) SetRegion(v string) *GetSQLJobDiagnosisRequest {
	s.Region = &v
	return s
}

func (s *GetSQLJobDiagnosisRequest) SetTenantId(v string) *GetSQLJobDiagnosisRequest {
	s.TenantId = &v
	return s
}

func (s *GetSQLJobDiagnosisRequest) Validate() error {
	return dara.Validate(s)
}

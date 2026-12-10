// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTriggerSQLJobDiagnosisRequest interface {
	dara.Model
	String() string
	GoString() string
	SetInstanceId(v string) *TriggerSQLJobDiagnosisRequest
	GetInstanceId() *string
	SetProjectName(v string) *TriggerSQLJobDiagnosisRequest
	GetProjectName() *string
	SetRegion(v string) *TriggerSQLJobDiagnosisRequest
	GetRegion() *string
	SetTenantId(v string) *TriggerSQLJobDiagnosisRequest
	GetTenantId() *string
}

type TriggerSQLJobDiagnosisRequest struct {
	// The ID of the SQL job instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20250101000000000g0000000001
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The name of the MaxCompute project to which the job instance belongs.
	//
	// This parameter is required.
	//
	// example:
	//
	// demo_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The region ID. If omitted, the region of the current request is used.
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

func (s TriggerSQLJobDiagnosisRequest) String() string {
	return dara.Prettify(s)
}

func (s TriggerSQLJobDiagnosisRequest) GoString() string {
	return s.String()
}

func (s *TriggerSQLJobDiagnosisRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *TriggerSQLJobDiagnosisRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *TriggerSQLJobDiagnosisRequest) GetRegion() *string {
	return s.Region
}

func (s *TriggerSQLJobDiagnosisRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *TriggerSQLJobDiagnosisRequest) SetInstanceId(v string) *TriggerSQLJobDiagnosisRequest {
	s.InstanceId = &v
	return s
}

func (s *TriggerSQLJobDiagnosisRequest) SetProjectName(v string) *TriggerSQLJobDiagnosisRequest {
	s.ProjectName = &v
	return s
}

func (s *TriggerSQLJobDiagnosisRequest) SetRegion(v string) *TriggerSQLJobDiagnosisRequest {
	s.Region = &v
	return s
}

func (s *TriggerSQLJobDiagnosisRequest) SetTenantId(v string) *TriggerSQLJobDiagnosisRequest {
	s.TenantId = &v
	return s
}

func (s *TriggerSQLJobDiagnosisRequest) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateCrossRegionReplicationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBackupRegion(v string) *CreateCrossRegionReplicationRequest
	GetBackupRegion() *string
	SetProjectName(v string) *CreateCrossRegionReplicationRequest
	GetProjectName() *string
	SetRegion(v string) *CreateCrossRegionReplicationRequest
	GetRegion() *string
	SetTenantId(v string) *CreateCrossRegionReplicationRequest
	GetTenantId() *string
}

type CreateCrossRegionReplicationRequest struct {
	// The backup region ID. This parameter is required. Select an available destination region for the project.
	//
	// This parameter is required.
	//
	// example:
	//
	// cn-hangzhou
	BackupRegion *string `json:"backupRegion,omitempty" xml:"backupRegion,omitempty"`
	// The name of the MaxCompute project that serves as the replication source. This parameter is required.
	//
	// This parameter is required.
	//
	// example:
	//
	// example_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The source region ID. This parameter is optional. The server preferentially uses the region where the default quota of the source project is located. If the project does not return this region, this parameter is used. If this parameter is also left empty, the region of the current request is used.
	//
	// example:
	//
	// cn-shanghai
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The tenant ID. This parameter is optional. The server determines the tenant based on the caller identity. Specifying this parameter does not change the tenant to which the task belongs.
	//
	// example:
	//
	// 1000000000000000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s CreateCrossRegionReplicationRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateCrossRegionReplicationRequest) GoString() string {
	return s.String()
}

func (s *CreateCrossRegionReplicationRequest) GetBackupRegion() *string {
	return s.BackupRegion
}

func (s *CreateCrossRegionReplicationRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *CreateCrossRegionReplicationRequest) GetRegion() *string {
	return s.Region
}

func (s *CreateCrossRegionReplicationRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CreateCrossRegionReplicationRequest) SetBackupRegion(v string) *CreateCrossRegionReplicationRequest {
	s.BackupRegion = &v
	return s
}

func (s *CreateCrossRegionReplicationRequest) SetProjectName(v string) *CreateCrossRegionReplicationRequest {
	s.ProjectName = &v
	return s
}

func (s *CreateCrossRegionReplicationRequest) SetRegion(v string) *CreateCrossRegionReplicationRequest {
	s.Region = &v
	return s
}

func (s *CreateCrossRegionReplicationRequest) SetTenantId(v string) *CreateCrossRegionReplicationRequest {
	s.TenantId = &v
	return s
}

func (s *CreateCrossRegionReplicationRequest) Validate() error {
	return dara.Validate(s)
}

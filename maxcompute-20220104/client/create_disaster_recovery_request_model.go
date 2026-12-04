// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDisasterRecoveryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetProjectName(v string) *CreateDisasterRecoveryRequest
	GetProjectName() *string
	SetRegion(v string) *CreateDisasterRecoveryRequest
	GetRegion() *string
	SetTenantId(v string) *CreateDisasterRecoveryRequest
	GetTenantId() *string
}

type CreateDisasterRecoveryRequest struct {
	// The name of the MaxCompute project for which you want to enable zone-disaster recovery. This parameter is required.
	//
	// This parameter is required.
	//
	// example:
	//
	// example_project
	ProjectName *string `json:"projectName,omitempty" xml:"projectName,omitempty"`
	// The ID of the region where the project is located. The server preferentially uses the region where the default quota of the project resides. If the project does not return this region, you must specify this parameter.
	//
	// example:
	//
	// cn-hangzhou
	Region *string `json:"region,omitempty" xml:"region,omitempty"`
	// The ID of the tenant to which the project belongs. If you omit this parameter or pass an empty string, the tenant ID of the current request identity is used.
	//
	// example:
	//
	// 1000000000000000
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s CreateDisasterRecoveryRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDisasterRecoveryRequest) GoString() string {
	return s.String()
}

func (s *CreateDisasterRecoveryRequest) GetProjectName() *string {
	return s.ProjectName
}

func (s *CreateDisasterRecoveryRequest) GetRegion() *string {
	return s.Region
}

func (s *CreateDisasterRecoveryRequest) GetTenantId() *string {
	return s.TenantId
}

func (s *CreateDisasterRecoveryRequest) SetProjectName(v string) *CreateDisasterRecoveryRequest {
	s.ProjectName = &v
	return s
}

func (s *CreateDisasterRecoveryRequest) SetRegion(v string) *CreateDisasterRecoveryRequest {
	s.Region = &v
	return s
}

func (s *CreateDisasterRecoveryRequest) SetTenantId(v string) *CreateDisasterRecoveryRequest {
	s.TenantId = &v
	return s
}

func (s *CreateDisasterRecoveryRequest) Validate() error {
	return dara.Validate(s)
}

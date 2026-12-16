// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListCrossCloudDeploymentCandidatesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDeploymentEnvironmentId(v int64) *ListCrossCloudDeploymentCandidatesRequest
	GetDeploymentEnvironmentId() *int64
	SetPageNumber(v int32) *ListCrossCloudDeploymentCandidatesRequest
	GetPageNumber() *int32
	SetPageSize(v int32) *ListCrossCloudDeploymentCandidatesRequest
	GetPageSize() *int32
	SetProjectId(v int64) *ListCrossCloudDeploymentCandidatesRequest
	GetProjectId() *int64
}

type ListCrossCloudDeploymentCandidatesRequest struct {
	// The ID of the cross-cloud deployment environment.
	//
	// This parameter is required.
	//
	// example:
	//
	// 101
	DeploymentEnvironmentId *int64 `json:"DeploymentEnvironmentId,omitempty" xml:"DeploymentEnvironmentId,omitempty"`
	// The page number. Pages start from 1.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page. Valid values: 1 to 100. Default value: 10.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the source workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10000
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s ListCrossCloudDeploymentCandidatesRequest) String() string {
	return dara.Prettify(s)
}

func (s ListCrossCloudDeploymentCandidatesRequest) GoString() string {
	return s.String()
}

func (s *ListCrossCloudDeploymentCandidatesRequest) GetDeploymentEnvironmentId() *int64 {
	return s.DeploymentEnvironmentId
}

func (s *ListCrossCloudDeploymentCandidatesRequest) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListCrossCloudDeploymentCandidatesRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListCrossCloudDeploymentCandidatesRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListCrossCloudDeploymentCandidatesRequest) SetDeploymentEnvironmentId(v int64) *ListCrossCloudDeploymentCandidatesRequest {
	s.DeploymentEnvironmentId = &v
	return s
}

func (s *ListCrossCloudDeploymentCandidatesRequest) SetPageNumber(v int32) *ListCrossCloudDeploymentCandidatesRequest {
	s.PageNumber = &v
	return s
}

func (s *ListCrossCloudDeploymentCandidatesRequest) SetPageSize(v int32) *ListCrossCloudDeploymentCandidatesRequest {
	s.PageSize = &v
	return s
}

func (s *ListCrossCloudDeploymentCandidatesRequest) SetProjectId(v int64) *ListCrossCloudDeploymentCandidatesRequest {
	s.ProjectId = &v
	return s
}

func (s *ListCrossCloudDeploymentCandidatesRequest) Validate() error {
	return dara.Validate(s)
}

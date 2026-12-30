// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetWorkspaceOperationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOperationId(v string) *GetWorkspaceOperationRequest
	GetOperationId() *string
	SetRegionId(v string) *GetWorkspaceOperationRequest
	GetRegionId() *string
}

type GetWorkspaceOperationRequest struct {
	// The operation ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// op-******
	OperationId *string `json:"operationId,omitempty" xml:"operationId,omitempty"`
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
}

func (s GetWorkspaceOperationRequest) String() string {
	return dara.Prettify(s)
}

func (s GetWorkspaceOperationRequest) GoString() string {
	return s.String()
}

func (s *GetWorkspaceOperationRequest) GetOperationId() *string {
	return s.OperationId
}

func (s *GetWorkspaceOperationRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *GetWorkspaceOperationRequest) SetOperationId(v string) *GetWorkspaceOperationRequest {
	s.OperationId = &v
	return s
}

func (s *GetWorkspaceOperationRequest) SetRegionId(v string) *GetWorkspaceOperationRequest {
	s.RegionId = &v
	return s
}

func (s *GetWorkspaceOperationRequest) Validate() error {
	return dara.Validate(s)
}

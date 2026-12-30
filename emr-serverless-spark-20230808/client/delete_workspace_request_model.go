// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteWorkspaceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetRegionId(v string) *DeleteWorkspaceRequest
	GetRegionId() *string
}

type DeleteWorkspaceRequest struct {
	// The region ID.
	//
	// example:
	//
	// cn-hangzhou
	RegionId *string `json:"regionId,omitempty" xml:"regionId,omitempty"`
}

func (s DeleteWorkspaceRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteWorkspaceRequest) GoString() string {
	return s.String()
}

func (s *DeleteWorkspaceRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *DeleteWorkspaceRequest) SetRegionId(v string) *DeleteWorkspaceRequest {
	s.RegionId = &v
	return s
}

func (s *DeleteWorkspaceRequest) Validate() error {
	return dara.Validate(s)
}

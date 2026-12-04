// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iApproveOsMigrationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDesktopId(v string) *ApproveOsMigrationRequest
	GetDesktopId() *string
	SetRegionId(v string) *ApproveOsMigrationRequest
	GetRegionId() *string
}

type ApproveOsMigrationRequest struct {
	// This parameter is required.
	DesktopId *string `json:"DesktopId,omitempty" xml:"DesktopId,omitempty"`
	RegionId  *string `json:"RegionId,omitempty" xml:"RegionId,omitempty"`
}

func (s ApproveOsMigrationRequest) String() string {
	return dara.Prettify(s)
}

func (s ApproveOsMigrationRequest) GoString() string {
	return s.String()
}

func (s *ApproveOsMigrationRequest) GetDesktopId() *string {
	return s.DesktopId
}

func (s *ApproveOsMigrationRequest) GetRegionId() *string {
	return s.RegionId
}

func (s *ApproveOsMigrationRequest) SetDesktopId(v string) *ApproveOsMigrationRequest {
	s.DesktopId = &v
	return s
}

func (s *ApproveOsMigrationRequest) SetRegionId(v string) *ApproveOsMigrationRequest {
	s.RegionId = &v
	return s
}

func (s *ApproveOsMigrationRequest) Validate() error {
	return dara.Validate(s)
}

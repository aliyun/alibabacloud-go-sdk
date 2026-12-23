// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryUserMinutesPermissionShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTenantContextShrink(v string) *QueryUserMinutesPermissionShrinkRequest
	GetTenantContextShrink() *string
	SetStaffId(v string) *QueryUserMinutesPermissionShrinkRequest
	GetStaffId() *string
	SetTaskUuid(v string) *QueryUserMinutesPermissionShrinkRequest
	GetTaskUuid() *string
}

type QueryUserMinutesPermissionShrinkRequest struct {
	TenantContextShrink *string `json:"TenantContext,omitempty" xml:"TenantContext,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// 352519
	StaffId *string `json:"staffId,omitempty" xml:"staffId,omitempty"`
	// This parameter is required.
	//
	// example:
	//
	// 76327569xxxxxxx3633305f35
	TaskUuid *string `json:"taskUuid,omitempty" xml:"taskUuid,omitempty"`
}

func (s QueryUserMinutesPermissionShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryUserMinutesPermissionShrinkRequest) GoString() string {
	return s.String()
}

func (s *QueryUserMinutesPermissionShrinkRequest) GetTenantContextShrink() *string {
	return s.TenantContextShrink
}

func (s *QueryUserMinutesPermissionShrinkRequest) GetStaffId() *string {
	return s.StaffId
}

func (s *QueryUserMinutesPermissionShrinkRequest) GetTaskUuid() *string {
	return s.TaskUuid
}

func (s *QueryUserMinutesPermissionShrinkRequest) SetTenantContextShrink(v string) *QueryUserMinutesPermissionShrinkRequest {
	s.TenantContextShrink = &v
	return s
}

func (s *QueryUserMinutesPermissionShrinkRequest) SetStaffId(v string) *QueryUserMinutesPermissionShrinkRequest {
	s.StaffId = &v
	return s
}

func (s *QueryUserMinutesPermissionShrinkRequest) SetTaskUuid(v string) *QueryUserMinutesPermissionShrinkRequest {
	s.TaskUuid = &v
	return s
}

func (s *QueryUserMinutesPermissionShrinkRequest) Validate() error {
	return dara.Validate(s)
}

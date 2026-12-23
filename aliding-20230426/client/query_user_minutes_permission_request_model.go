// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryUserMinutesPermissionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetTenantContext(v *QueryUserMinutesPermissionRequestTenantContext) *QueryUserMinutesPermissionRequest
	GetTenantContext() *QueryUserMinutesPermissionRequestTenantContext
	SetStaffId(v string) *QueryUserMinutesPermissionRequest
	GetStaffId() *string
	SetTaskUuid(v string) *QueryUserMinutesPermissionRequest
	GetTaskUuid() *string
}

type QueryUserMinutesPermissionRequest struct {
	TenantContext *QueryUserMinutesPermissionRequestTenantContext `json:"TenantContext,omitempty" xml:"TenantContext,omitempty" type:"Struct"`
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

func (s QueryUserMinutesPermissionRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryUserMinutesPermissionRequest) GoString() string {
	return s.String()
}

func (s *QueryUserMinutesPermissionRequest) GetTenantContext() *QueryUserMinutesPermissionRequestTenantContext {
	return s.TenantContext
}

func (s *QueryUserMinutesPermissionRequest) GetStaffId() *string {
	return s.StaffId
}

func (s *QueryUserMinutesPermissionRequest) GetTaskUuid() *string {
	return s.TaskUuid
}

func (s *QueryUserMinutesPermissionRequest) SetTenantContext(v *QueryUserMinutesPermissionRequestTenantContext) *QueryUserMinutesPermissionRequest {
	s.TenantContext = v
	return s
}

func (s *QueryUserMinutesPermissionRequest) SetStaffId(v string) *QueryUserMinutesPermissionRequest {
	s.StaffId = &v
	return s
}

func (s *QueryUserMinutesPermissionRequest) SetTaskUuid(v string) *QueryUserMinutesPermissionRequest {
	s.TaskUuid = &v
	return s
}

func (s *QueryUserMinutesPermissionRequest) Validate() error {
	if s.TenantContext != nil {
		if err := s.TenantContext.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type QueryUserMinutesPermissionRequestTenantContext struct {
	// example:
	//
	// xxxxxx
	TenantId *string `json:"tenantId,omitempty" xml:"tenantId,omitempty"`
}

func (s QueryUserMinutesPermissionRequestTenantContext) String() string {
	return dara.Prettify(s)
}

func (s QueryUserMinutesPermissionRequestTenantContext) GoString() string {
	return s.String()
}

func (s *QueryUserMinutesPermissionRequestTenantContext) GetTenantId() *string {
	return s.TenantId
}

func (s *QueryUserMinutesPermissionRequestTenantContext) SetTenantId(v string) *QueryUserMinutesPermissionRequestTenantContext {
	s.TenantId = &v
	return s
}

func (s *QueryUserMinutesPermissionRequestTenantContext) Validate() error {
	return dara.Validate(s)
}

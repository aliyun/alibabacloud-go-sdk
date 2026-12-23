// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryUserMinutesPermissionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetHasPermission(v bool) *QueryUserMinutesPermissionResponseBody
	GetHasPermission() *bool
	SetRequestId(v string) *QueryUserMinutesPermissionResponseBody
	GetRequestId() *string
	SetRoleType(v string) *QueryUserMinutesPermissionResponseBody
	GetRoleType() *string
	SetStaffId(v string) *QueryUserMinutesPermissionResponseBody
	GetStaffId() *string
	SetTaskUuid(v string) *QueryUserMinutesPermissionResponseBody
	GetTaskUuid() *string
	SetVendorRequestId(v string) *QueryUserMinutesPermissionResponseBody
	GetVendorRequestId() *string
	SetVendorType(v string) *QueryUserMinutesPermissionResponseBody
	GetVendorType() *string
}

type QueryUserMinutesPermissionResponseBody struct {
	HasPermission *bool `json:"hasPermission,omitempty" xml:"hasPermission,omitempty"`
	// example:
	//
	// 0FAAEC9C-C6C8-5C87-AF8E-1195889BBXXX
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	RoleType  *string `json:"roleType,omitempty" xml:"roleType,omitempty"`
	StaffId   *string `json:"staffId,omitempty" xml:"staffId,omitempty"`
	TaskUuid  *string `json:"taskUuid,omitempty" xml:"taskUuid,omitempty"`
	// example:
	//
	// 0FAAEC9C-C6C8-5C87-AF8E-1195889BBXXX
	VendorRequestId *string `json:"vendorRequestId,omitempty" xml:"vendorRequestId,omitempty"`
	// example:
	//
	// dingtalk
	VendorType *string `json:"vendorType,omitempty" xml:"vendorType,omitempty"`
}

func (s QueryUserMinutesPermissionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s QueryUserMinutesPermissionResponseBody) GoString() string {
	return s.String()
}

func (s *QueryUserMinutesPermissionResponseBody) GetHasPermission() *bool {
	return s.HasPermission
}

func (s *QueryUserMinutesPermissionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *QueryUserMinutesPermissionResponseBody) GetRoleType() *string {
	return s.RoleType
}

func (s *QueryUserMinutesPermissionResponseBody) GetStaffId() *string {
	return s.StaffId
}

func (s *QueryUserMinutesPermissionResponseBody) GetTaskUuid() *string {
	return s.TaskUuid
}

func (s *QueryUserMinutesPermissionResponseBody) GetVendorRequestId() *string {
	return s.VendorRequestId
}

func (s *QueryUserMinutesPermissionResponseBody) GetVendorType() *string {
	return s.VendorType
}

func (s *QueryUserMinutesPermissionResponseBody) SetHasPermission(v bool) *QueryUserMinutesPermissionResponseBody {
	s.HasPermission = &v
	return s
}

func (s *QueryUserMinutesPermissionResponseBody) SetRequestId(v string) *QueryUserMinutesPermissionResponseBody {
	s.RequestId = &v
	return s
}

func (s *QueryUserMinutesPermissionResponseBody) SetRoleType(v string) *QueryUserMinutesPermissionResponseBody {
	s.RoleType = &v
	return s
}

func (s *QueryUserMinutesPermissionResponseBody) SetStaffId(v string) *QueryUserMinutesPermissionResponseBody {
	s.StaffId = &v
	return s
}

func (s *QueryUserMinutesPermissionResponseBody) SetTaskUuid(v string) *QueryUserMinutesPermissionResponseBody {
	s.TaskUuid = &v
	return s
}

func (s *QueryUserMinutesPermissionResponseBody) SetVendorRequestId(v string) *QueryUserMinutesPermissionResponseBody {
	s.VendorRequestId = &v
	return s
}

func (s *QueryUserMinutesPermissionResponseBody) SetVendorType(v string) *QueryUserMinutesPermissionResponseBody {
	s.VendorType = &v
	return s
}

func (s *QueryUserMinutesPermissionResponseBody) Validate() error {
	return dara.Validate(s)
}

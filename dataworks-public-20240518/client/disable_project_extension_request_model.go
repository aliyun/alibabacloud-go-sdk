// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableProjectExtensionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExtensionCode(v string) *DisableProjectExtensionRequest
	GetExtensionCode() *string
	SetProjectId(v int64) *DisableProjectExtensionRequest
	GetProjectId() *int64
}

type DisableProjectExtensionRequest struct {
	// The unique code of the extension. You can obtain the code of a custom extension from PagingInfo.Extensions returned by ListExtensions.
	//
	// This parameter is required.
	//
	// example:
	//
	// a12bc3456789426e9f013ab456789def
	ExtensionCode *string `json:"ExtensionCode,omitempty" xml:"ExtensionCode,omitempty"`
	// The ID of the target workspace. The value must be a positive integer. You can view the ID in the workspace list of the DataWorks console.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s DisableProjectExtensionRequest) String() string {
	return dara.Prettify(s)
}

func (s DisableProjectExtensionRequest) GoString() string {
	return s.String()
}

func (s *DisableProjectExtensionRequest) GetExtensionCode() *string {
	return s.ExtensionCode
}

func (s *DisableProjectExtensionRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *DisableProjectExtensionRequest) SetExtensionCode(v string) *DisableProjectExtensionRequest {
	s.ExtensionCode = &v
	return s
}

func (s *DisableProjectExtensionRequest) SetProjectId(v int64) *DisableProjectExtensionRequest {
	s.ProjectId = &v
	return s
}

func (s *DisableProjectExtensionRequest) Validate() error {
	return dara.Validate(s)
}

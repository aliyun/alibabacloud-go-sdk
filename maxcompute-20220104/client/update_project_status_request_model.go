// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateProjectStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetStatus(v string) *UpdateProjectStatusRequest
	GetStatus() *string
}

type UpdateProjectStatusRequest struct {
	// The target status of the project. Set this parameter to READONLY to set the project to read-only. Set this parameter to AVAILABLE to restore a user-frozen project. If you specify FROZEN, the project is frozen by the user and the status is recorded as FROZEN_BY_USER. You cannot use this API operation to unfreeze a project that is frozen by the system.
	//
	// example:
	//
	// READONLY
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s UpdateProjectStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateProjectStatusRequest) GoString() string {
	return s.String()
}

func (s *UpdateProjectStatusRequest) GetStatus() *string {
	return s.Status
}

func (s *UpdateProjectStatusRequest) SetStatus(v string) *UpdateProjectStatusRequest {
	s.Status = &v
	return s
}

func (s *UpdateProjectStatusRequest) Validate() error {
	return dara.Validate(s)
}

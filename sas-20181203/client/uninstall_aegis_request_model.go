// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUninstallAegisRequest interface {
	dara.Model
	String() string
	GoString() string
	SetReason(v string) *UninstallAegisRequest
	GetReason() *string
	SetUuids(v string) *UninstallAegisRequest
	GetUuids() *string
}

type UninstallAegisRequest struct {
	// The reason for performing the current operation.
	//
	// example:
	//
	// already config in another way
	Reason *string `json:"Reason,omitempty" xml:"Reason,omitempty"`
	// The list of UUIDs of the client machines to uninstall. Separate multiple UUIDs with commas.
	//
	// This parameter is required.
	//
	// example:
	//
	// f56406cb-916d-42db-b6f7-2ff79e34****
	Uuids *string `json:"Uuids,omitempty" xml:"Uuids,omitempty"`
}

func (s UninstallAegisRequest) String() string {
	return dara.Prettify(s)
}

func (s UninstallAegisRequest) GoString() string {
	return s.String()
}

func (s *UninstallAegisRequest) GetReason() *string {
	return s.Reason
}

func (s *UninstallAegisRequest) GetUuids() *string {
	return s.Uuids
}

func (s *UninstallAegisRequest) SetReason(v string) *UninstallAegisRequest {
	s.Reason = &v
	return s
}

func (s *UninstallAegisRequest) SetUuids(v string) *UninstallAegisRequest {
	s.Uuids = &v
	return s
}

func (s *UninstallAegisRequest) Validate() error {
	return dara.Validate(s)
}

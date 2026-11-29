// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateEvaluatorVersionStatusRequest interface {
	dara.Model
	String() string
	GoString() string
	SetExpectedStatus(v string) *UpdateEvaluatorVersionStatusRequest
	GetExpectedStatus() *string
	SetStatus(v string) *UpdateEvaluatorVersionStatusRequest
	GetStatus() *string
	SetVersion(v string) *UpdateEvaluatorVersionStatusRequest
	GetVersion() *string
	SetVersionDescription(v string) *UpdateEvaluatorVersionStatusRequest
	GetVersionDescription() *string
}

type UpdateEvaluatorVersionStatusRequest struct {
	// The expected current status. Valid values: DRAFT, PUBLISHED, and OFFLINE. If the specified value does not match the actual status, the API returns a 409 error.
	//
	// example:
	//
	// DRAFT
	ExpectedStatus *string `json:"expectedStatus,omitempty" xml:"expectedStatus,omitempty"`
	// The target status. Valid values:
	//
	// - PUBLISHED: Publishes a draft for the first time or brings an offline version back online.
	//
	// - OFFLINE: Takes a published version offline.
	//
	// This parameter is required.
	//
	// example:
	//
	// PUBLISHED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The version number to update. The maximum length is 64 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// v3
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
	// The version description provided when a draft is published for the first time. The maximum length is 256 characters.
	//
	// example:
	//
	// Added scoring rules for answer accuracy
	VersionDescription *string `json:"versionDescription,omitempty" xml:"versionDescription,omitempty"`
}

func (s UpdateEvaluatorVersionStatusRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateEvaluatorVersionStatusRequest) GoString() string {
	return s.String()
}

func (s *UpdateEvaluatorVersionStatusRequest) GetExpectedStatus() *string {
	return s.ExpectedStatus
}

func (s *UpdateEvaluatorVersionStatusRequest) GetStatus() *string {
	return s.Status
}

func (s *UpdateEvaluatorVersionStatusRequest) GetVersion() *string {
	return s.Version
}

func (s *UpdateEvaluatorVersionStatusRequest) GetVersionDescription() *string {
	return s.VersionDescription
}

func (s *UpdateEvaluatorVersionStatusRequest) SetExpectedStatus(v string) *UpdateEvaluatorVersionStatusRequest {
	s.ExpectedStatus = &v
	return s
}

func (s *UpdateEvaluatorVersionStatusRequest) SetStatus(v string) *UpdateEvaluatorVersionStatusRequest {
	s.Status = &v
	return s
}

func (s *UpdateEvaluatorVersionStatusRequest) SetVersion(v string) *UpdateEvaluatorVersionStatusRequest {
	s.Version = &v
	return s
}

func (s *UpdateEvaluatorVersionStatusRequest) SetVersionDescription(v string) *UpdateEvaluatorVersionStatusRequest {
	s.VersionDescription = &v
	return s
}

func (s *UpdateEvaluatorVersionStatusRequest) Validate() error {
	return dara.Validate(s)
}

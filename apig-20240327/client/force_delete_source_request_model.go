// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iForceDeleteSourceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetConfirmationToken(v string) *ForceDeleteSourceRequest
	GetConfirmationToken() *string
	SetDryRun(v bool) *ForceDeleteSourceRequest
	GetDryRun() *bool
}

type ForceDeleteSourceRequest struct {
	// The short-lived confirmation token returned by the preview. This parameter is required when dryRun is set to false.
	//
	// example:
	//
	// Zm9yY2UgZGVsZXRlIGRvY3VtZW50YXRpb24gdG9rZW4
	ConfirmationToken *string `json:"confirmationToken,omitempty" xml:"confirmationToken,omitempty"`
	// Specifies whether to run in preview mode. A value of true indicates preview only. A value of false indicates that the user has verified and confirmed the deletion.
	//
	// This parameter is required.
	DryRun *bool `json:"dryRun,omitempty" xml:"dryRun,omitempty"`
}

func (s ForceDeleteSourceRequest) String() string {
	return dara.Prettify(s)
}

func (s ForceDeleteSourceRequest) GoString() string {
	return s.String()
}

func (s *ForceDeleteSourceRequest) GetConfirmationToken() *string {
	return s.ConfirmationToken
}

func (s *ForceDeleteSourceRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *ForceDeleteSourceRequest) SetConfirmationToken(v string) *ForceDeleteSourceRequest {
	s.ConfirmationToken = &v
	return s
}

func (s *ForceDeleteSourceRequest) SetDryRun(v bool) *ForceDeleteSourceRequest {
	s.DryRun = &v
	return s
}

func (s *ForceDeleteSourceRequest) Validate() error {
	return dara.Validate(s)
}

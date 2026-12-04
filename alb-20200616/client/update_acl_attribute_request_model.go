// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAclAttributeRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAclId(v string) *UpdateAclAttributeRequest
	GetAclId() *string
	SetAclName(v string) *UpdateAclAttributeRequest
	GetAclName() *string
	SetClientToken(v string) *UpdateAclAttributeRequest
	GetClientToken() *string
	SetDryRun(v bool) *UpdateAclAttributeRequest
	GetDryRun() *bool
}

type UpdateAclAttributeRequest struct {
	// The ID of the ACL.
	//
	// This parameter is required.
	//
	// example:
	//
	// acl-hp34s2h0xx1ht4nwo****
	AclId *string `json:"AclId,omitempty" xml:"AclId,omitempty"`
	// The name of the ACL. The name must be 2 to 128 characters long. It must start with a letter, a Chinese character, or a digit, and can contain digits, periods (.), underscores (_), hyphens (-), and spaces.
	//
	// This parameter is required.
	//
	// example:
	//
	// test-acl
	AclName *string `json:"AclName,omitempty" xml:"AclName,omitempty"`
	// A client-generated token that ensures request idempotence. The token must be unique for each request. The token can contain only ASCII characters and cannot exceed 64 characters in length.
	//
	// > If you do not specify this parameter, the system automatically uses the request\"s `RequestId` as the `ClientToken`.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to perform a dry run on the request. Valid values:
	//
	// - **true**: performs a check on the request without modifying the resource. The system checks for required parameters, valid request formats, and service limits. If the check fails, an error is returned. If the check succeeds, the system returns the `DryRunOperation` error code.
	//
	// - **false*	- (default): sends a normal request. If the request passes the check, the system performs the operation and returns an HTTP `2xx` status code.
	//
	// example:
	//
	// true
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
}

func (s UpdateAclAttributeRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateAclAttributeRequest) GoString() string {
	return s.String()
}

func (s *UpdateAclAttributeRequest) GetAclId() *string {
	return s.AclId
}

func (s *UpdateAclAttributeRequest) GetAclName() *string {
	return s.AclName
}

func (s *UpdateAclAttributeRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateAclAttributeRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *UpdateAclAttributeRequest) SetAclId(v string) *UpdateAclAttributeRequest {
	s.AclId = &v
	return s
}

func (s *UpdateAclAttributeRequest) SetAclName(v string) *UpdateAclAttributeRequest {
	s.AclName = &v
	return s
}

func (s *UpdateAclAttributeRequest) SetClientToken(v string) *UpdateAclAttributeRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateAclAttributeRequest) SetDryRun(v bool) *UpdateAclAttributeRequest {
	s.DryRun = &v
	return s
}

func (s *UpdateAclAttributeRequest) Validate() error {
	return dara.Validate(s)
}

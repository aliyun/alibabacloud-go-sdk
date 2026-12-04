// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddEntriesToAclRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAclEntries(v []*AddEntriesToAclRequestAclEntries) *AddEntriesToAclRequest
	GetAclEntries() []*AddEntriesToAclRequestAclEntries
	SetAclId(v string) *AddEntriesToAclRequest
	GetAclId() *string
	SetClientToken(v string) *AddEntriesToAclRequest
	GetClientToken() *string
	SetDryRun(v bool) *AddEntriesToAclRequest
	GetDryRun() *bool
}

type AddEntriesToAclRequest struct {
	// The list of access control entries to be added. You can add up to 20 access control entries in a single call.
	//
	// This parameter is required.
	AclEntries []*AddEntriesToAclRequestAclEntries `json:"AclEntries,omitempty" xml:"AclEntries,omitempty" type:"Repeated"`
	// The ACL instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// acl-hp34s2h0xx1ht4nwo****
	AclId *string `json:"AclId,omitempty" xml:"AclId,omitempty"`
	// The client token that is used to ensure the idempotence of the request.
	//
	// You can generate the parameter value from your client and make sure that the value is unique across different requests. The ClientToken parameter supports only ASCII characters.
	//
	// > If you do not specify this parameter, the system automatically uses the **RequestId*	- of the API request as the **ClientToken**. The **RequestId*	- of each API request is unique.
	//
	// example:
	//
	// 5A2CFF0E-5718-45B5-9D4D-70B3******
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Specifies whether to only precheck the request. Valid values:
	//
	// - **true**: The system prechecks the request without adding IP entries to the access control policy group. The system checks whether the required parameters are specified, the request format, and the service limits. If the request fails the precheck, the corresponding error is returned. If the request passes the precheck, the `DryRunOperation` error code is returned.
	//
	// - **false*	- (default): The system sends a normal request. If the request passes the precheck, the system returns an HTTP 2xx status code and performs the operation.
	//
	// example:
	//
	// false
	DryRun *bool `json:"DryRun,omitempty" xml:"DryRun,omitempty"`
}

func (s AddEntriesToAclRequest) String() string {
	return dara.Prettify(s)
}

func (s AddEntriesToAclRequest) GoString() string {
	return s.String()
}

func (s *AddEntriesToAclRequest) GetAclEntries() []*AddEntriesToAclRequestAclEntries {
	return s.AclEntries
}

func (s *AddEntriesToAclRequest) GetAclId() *string {
	return s.AclId
}

func (s *AddEntriesToAclRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *AddEntriesToAclRequest) GetDryRun() *bool {
	return s.DryRun
}

func (s *AddEntriesToAclRequest) SetAclEntries(v []*AddEntriesToAclRequestAclEntries) *AddEntriesToAclRequest {
	s.AclEntries = v
	return s
}

func (s *AddEntriesToAclRequest) SetAclId(v string) *AddEntriesToAclRequest {
	s.AclId = &v
	return s
}

func (s *AddEntriesToAclRequest) SetClientToken(v string) *AddEntriesToAclRequest {
	s.ClientToken = &v
	return s
}

func (s *AddEntriesToAclRequest) SetDryRun(v bool) *AddEntriesToAclRequest {
	s.DryRun = &v
	return s
}

func (s *AddEntriesToAclRequest) Validate() error {
	if s.AclEntries != nil {
		for _, item := range s.AclEntries {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type AddEntriesToAclRequestAclEntries struct {
	// The description of the access control entry. The description must be 2 to 256 characters in length, and can contain letters, digits, Chinese characters, commas (,), periods (.), semicolons (;), forward slashes (/), at signs (@), underscores (_), and hyphens (-).
	//
	// You can add up to 20 access control entries in a single call.
	//
	// example:
	//
	// test-entry
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The CIDR block of the access control entry.
	//
	// This parameter is required.
	//
	// example:
	//
	// 10.0.1.0/24
	Entry *string `json:"Entry,omitempty" xml:"Entry,omitempty"`
}

func (s AddEntriesToAclRequestAclEntries) String() string {
	return dara.Prettify(s)
}

func (s AddEntriesToAclRequestAclEntries) GoString() string {
	return s.String()
}

func (s *AddEntriesToAclRequestAclEntries) GetDescription() *string {
	return s.Description
}

func (s *AddEntriesToAclRequestAclEntries) GetEntry() *string {
	return s.Entry
}

func (s *AddEntriesToAclRequestAclEntries) SetDescription(v string) *AddEntriesToAclRequestAclEntries {
	s.Description = &v
	return s
}

func (s *AddEntriesToAclRequestAclEntries) SetEntry(v string) *AddEntriesToAclRequestAclEntries {
	s.Entry = &v
	return s
}

func (s *AddEntriesToAclRequestAclEntries) Validate() error {
	return dara.Validate(s)
}

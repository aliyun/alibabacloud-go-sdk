// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDomainRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDomainName(v string) *CreateDomainRequest
	GetDomainName() *string
	SetOwnerId(v int64) *CreateDomainRequest
	GetOwnerId() *int64
	SetResourceOwnerAccount(v string) *CreateDomainRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *CreateDomainRequest
	GetResourceOwnerId() *int64
	SetDkimSelector(v string) *CreateDomainRequest
	GetDkimSelector() *string
}

type CreateDomainRequest struct {
	// The domain name. The value must be 1 to 50 characters in length and can contain digits, uppercase letters, lowercase letters, periods (.), and hyphens (-).
	//
	// This parameter is required.
	//
	// example:
	//
	// sub.example.com
	DomainName           *string `json:"DomainName,omitempty" xml:"DomainName,omitempty"`
	OwnerId              *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The selector field in the DomainKeys Identified Mail (DKIM) protocol, which is used to identify a specific public key.
	//
	// Leave this parameter empty. The system automatically generates a value based on the cluster information.
	//
	// If you manually specify a value, for example, if the sending domain name is sub.example.com and the dkimSelector is set to default, the host record is default._domainkey.sub.
	//
	// Constraints:
	//
	// 1. The value can be up to 60 characters in length.
	//
	// 2. The value must consist of visible characters.
	//
	// 3. The value cannot start with a hyphen (-).
	//
	// 4. The value cannot end with a hyphen (-).
	//
	// 5. The value cannot contain the following characters: _ :;/!*~.@#$%^&()+=[{]}|?<>,"\"\
	//
	// example:
	//
	// default
	DkimSelector *string `json:"dkimSelector,omitempty" xml:"dkimSelector,omitempty"`
}

func (s CreateDomainRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDomainRequest) GoString() string {
	return s.String()
}

func (s *CreateDomainRequest) GetDomainName() *string {
	return s.DomainName
}

func (s *CreateDomainRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *CreateDomainRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *CreateDomainRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *CreateDomainRequest) GetDkimSelector() *string {
	return s.DkimSelector
}

func (s *CreateDomainRequest) SetDomainName(v string) *CreateDomainRequest {
	s.DomainName = &v
	return s
}

func (s *CreateDomainRequest) SetOwnerId(v int64) *CreateDomainRequest {
	s.OwnerId = &v
	return s
}

func (s *CreateDomainRequest) SetResourceOwnerAccount(v string) *CreateDomainRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *CreateDomainRequest) SetResourceOwnerId(v int64) *CreateDomainRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *CreateDomainRequest) SetDkimSelector(v string) *CreateDomainRequest {
	s.DkimSelector = &v
	return s
}

func (s *CreateDomainRequest) Validate() error {
	return dara.Validate(s)
}

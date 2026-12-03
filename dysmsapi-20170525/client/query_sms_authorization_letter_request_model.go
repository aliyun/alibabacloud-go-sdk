// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQuerySmsAuthorizationLetterRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAuthorizationLetterIdList(v []*int64) *QuerySmsAuthorizationLetterRequest
	GetAuthorizationLetterIdList() []*int64
	SetOrganizationCode(v string) *QuerySmsAuthorizationLetterRequest
	GetOrganizationCode() *string
	SetOwnerId(v int64) *QuerySmsAuthorizationLetterRequest
	GetOwnerId() *int64
	SetResourceOwnerAccount(v string) *QuerySmsAuthorizationLetterRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *QuerySmsAuthorizationLetterRequest
	GetResourceOwnerId() *int64
	SetSignName(v string) *QuerySmsAuthorizationLetterRequest
	GetSignName() *string
	SetState(v string) *QuerySmsAuthorizationLetterRequest
	GetState() *string
	SetStatus(v string) *QuerySmsAuthorizationLetterRequest
	GetStatus() *string
}

type QuerySmsAuthorizationLetterRequest struct {
	// The list of authorization letter IDs.
	AuthorizationLetterIdList []*int64 `json:"AuthorizationLetterIdList,omitempty" xml:"AuthorizationLetterIdList,omitempty" type:"Repeated"`
	// The unified social credit code of the authorizing party. The length cannot exceed 150 characters.
	//
	// example:
	//
	// 9****************A
	OrganizationCode     *string `json:"OrganizationCode,omitempty" xml:"OrganizationCode,omitempty"`
	OwnerId              *int64  `json:"OwnerId,omitempty" xml:"OwnerId,omitempty"`
	ResourceOwnerAccount *string `json:"ResourceOwnerAccount,omitempty" xml:"ResourceOwnerAccount,omitempty"`
	ResourceOwnerId      *int64  `json:"ResourceOwnerId,omitempty" xml:"ResourceOwnerId,omitempty"`
	// The signature name. If the authorization scope includes multiple signatures when you create the authorization letter, the authorization letters that contain this signature are returned.
	//
	// example:
	//
	// Cainiao Network
	SignName *string `json:"SignName,omitempty" xml:"SignName,omitempty"`
	// The review status of the authorization letter, which is related to the signature review status. Valid values:
	//
	// - **INT**: Pending review. The authorization letter is created and enters the review process after you submit a signature application.
	//
	// - **PASSED**: Approved. When a signature in the authorized signature scope of the authorization letter is approved, the status of the authorization letter changes to PASSED.
	//
	// example:
	//
	// PASSED
	State *string `json:"State,omitempty" xml:"State,omitempty"`
	// The availability status of the authorization letter, which is related to the validity period of the authorization letter. Valid values:
	//
	// - **VALID**: Available. The authorization letter is within its validity period.
	//
	// - **INVALID**: Unavailable. The authorization letter has expired.
	//
	// example:
	//
	// VALID
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s QuerySmsAuthorizationLetterRequest) String() string {
	return dara.Prettify(s)
}

func (s QuerySmsAuthorizationLetterRequest) GoString() string {
	return s.String()
}

func (s *QuerySmsAuthorizationLetterRequest) GetAuthorizationLetterIdList() []*int64 {
	return s.AuthorizationLetterIdList
}

func (s *QuerySmsAuthorizationLetterRequest) GetOrganizationCode() *string {
	return s.OrganizationCode
}

func (s *QuerySmsAuthorizationLetterRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *QuerySmsAuthorizationLetterRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *QuerySmsAuthorizationLetterRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *QuerySmsAuthorizationLetterRequest) GetSignName() *string {
	return s.SignName
}

func (s *QuerySmsAuthorizationLetterRequest) GetState() *string {
	return s.State
}

func (s *QuerySmsAuthorizationLetterRequest) GetStatus() *string {
	return s.Status
}

func (s *QuerySmsAuthorizationLetterRequest) SetAuthorizationLetterIdList(v []*int64) *QuerySmsAuthorizationLetterRequest {
	s.AuthorizationLetterIdList = v
	return s
}

func (s *QuerySmsAuthorizationLetterRequest) SetOrganizationCode(v string) *QuerySmsAuthorizationLetterRequest {
	s.OrganizationCode = &v
	return s
}

func (s *QuerySmsAuthorizationLetterRequest) SetOwnerId(v int64) *QuerySmsAuthorizationLetterRequest {
	s.OwnerId = &v
	return s
}

func (s *QuerySmsAuthorizationLetterRequest) SetResourceOwnerAccount(v string) *QuerySmsAuthorizationLetterRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *QuerySmsAuthorizationLetterRequest) SetResourceOwnerId(v int64) *QuerySmsAuthorizationLetterRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *QuerySmsAuthorizationLetterRequest) SetSignName(v string) *QuerySmsAuthorizationLetterRequest {
	s.SignName = &v
	return s
}

func (s *QuerySmsAuthorizationLetterRequest) SetState(v string) *QuerySmsAuthorizationLetterRequest {
	s.State = &v
	return s
}

func (s *QuerySmsAuthorizationLetterRequest) SetStatus(v string) *QuerySmsAuthorizationLetterRequest {
	s.Status = &v
	return s
}

func (s *QuerySmsAuthorizationLetterRequest) Validate() error {
	return dara.Validate(s)
}

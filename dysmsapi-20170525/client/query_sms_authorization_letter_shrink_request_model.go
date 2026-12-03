// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQuerySmsAuthorizationLetterShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAuthorizationLetterIdListShrink(v string) *QuerySmsAuthorizationLetterShrinkRequest
	GetAuthorizationLetterIdListShrink() *string
	SetOrganizationCode(v string) *QuerySmsAuthorizationLetterShrinkRequest
	GetOrganizationCode() *string
	SetOwnerId(v int64) *QuerySmsAuthorizationLetterShrinkRequest
	GetOwnerId() *int64
	SetResourceOwnerAccount(v string) *QuerySmsAuthorizationLetterShrinkRequest
	GetResourceOwnerAccount() *string
	SetResourceOwnerId(v int64) *QuerySmsAuthorizationLetterShrinkRequest
	GetResourceOwnerId() *int64
	SetSignName(v string) *QuerySmsAuthorizationLetterShrinkRequest
	GetSignName() *string
	SetState(v string) *QuerySmsAuthorizationLetterShrinkRequest
	GetState() *string
	SetStatus(v string) *QuerySmsAuthorizationLetterShrinkRequest
	GetStatus() *string
}

type QuerySmsAuthorizationLetterShrinkRequest struct {
	// The list of authorization letter IDs.
	AuthorizationLetterIdListShrink *string `json:"AuthorizationLetterIdList,omitempty" xml:"AuthorizationLetterIdList,omitempty"`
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

func (s QuerySmsAuthorizationLetterShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s QuerySmsAuthorizationLetterShrinkRequest) GoString() string {
	return s.String()
}

func (s *QuerySmsAuthorizationLetterShrinkRequest) GetAuthorizationLetterIdListShrink() *string {
	return s.AuthorizationLetterIdListShrink
}

func (s *QuerySmsAuthorizationLetterShrinkRequest) GetOrganizationCode() *string {
	return s.OrganizationCode
}

func (s *QuerySmsAuthorizationLetterShrinkRequest) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *QuerySmsAuthorizationLetterShrinkRequest) GetResourceOwnerAccount() *string {
	return s.ResourceOwnerAccount
}

func (s *QuerySmsAuthorizationLetterShrinkRequest) GetResourceOwnerId() *int64 {
	return s.ResourceOwnerId
}

func (s *QuerySmsAuthorizationLetterShrinkRequest) GetSignName() *string {
	return s.SignName
}

func (s *QuerySmsAuthorizationLetterShrinkRequest) GetState() *string {
	return s.State
}

func (s *QuerySmsAuthorizationLetterShrinkRequest) GetStatus() *string {
	return s.Status
}

func (s *QuerySmsAuthorizationLetterShrinkRequest) SetAuthorizationLetterIdListShrink(v string) *QuerySmsAuthorizationLetterShrinkRequest {
	s.AuthorizationLetterIdListShrink = &v
	return s
}

func (s *QuerySmsAuthorizationLetterShrinkRequest) SetOrganizationCode(v string) *QuerySmsAuthorizationLetterShrinkRequest {
	s.OrganizationCode = &v
	return s
}

func (s *QuerySmsAuthorizationLetterShrinkRequest) SetOwnerId(v int64) *QuerySmsAuthorizationLetterShrinkRequest {
	s.OwnerId = &v
	return s
}

func (s *QuerySmsAuthorizationLetterShrinkRequest) SetResourceOwnerAccount(v string) *QuerySmsAuthorizationLetterShrinkRequest {
	s.ResourceOwnerAccount = &v
	return s
}

func (s *QuerySmsAuthorizationLetterShrinkRequest) SetResourceOwnerId(v int64) *QuerySmsAuthorizationLetterShrinkRequest {
	s.ResourceOwnerId = &v
	return s
}

func (s *QuerySmsAuthorizationLetterShrinkRequest) SetSignName(v string) *QuerySmsAuthorizationLetterShrinkRequest {
	s.SignName = &v
	return s
}

func (s *QuerySmsAuthorizationLetterShrinkRequest) SetState(v string) *QuerySmsAuthorizationLetterShrinkRequest {
	s.State = &v
	return s
}

func (s *QuerySmsAuthorizationLetterShrinkRequest) SetStatus(v string) *QuerySmsAuthorizationLetterShrinkRequest {
	s.Status = &v
	return s
}

func (s *QuerySmsAuthorizationLetterShrinkRequest) Validate() error {
	return dara.Validate(s)
}

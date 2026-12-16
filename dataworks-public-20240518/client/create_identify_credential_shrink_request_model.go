// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateIdentifyCredentialShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIdentifyCredentialShrink(v string) *CreateIdentifyCredentialShrinkRequest
	GetIdentifyCredentialShrink() *string
}

type CreateIdentifyCredentialShrinkRequest struct {
	// Required when creating an identity credential. You must specify `UserId` (the DataWorks user ID of the target user), `UserType`, and `DataSource`. In `DataSource`, `Type`, `Role`, `UserName`, `Password`, and `InstanceId` are required.
	//
	// example:
	//
	// {
	//
	//   "UserId": "1234567890123456",
	//
	//   "UserType": "SubAccount",
	//
	//   "DataSource": {
	//
	//     "Type": "starrocks",
	//
	//     "Role": "RegularUser",
	//
	//     "UserName": "example_user",
	//
	//     "Password": "Example-Password-123!",
	//
	//     "InstanceId": "710000000001"
	//
	//   }
	//
	// }
	IdentifyCredentialShrink *string `json:"IdentifyCredential,omitempty" xml:"IdentifyCredential,omitempty"`
}

func (s CreateIdentifyCredentialShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateIdentifyCredentialShrinkRequest) GoString() string {
	return s.String()
}

func (s *CreateIdentifyCredentialShrinkRequest) GetIdentifyCredentialShrink() *string {
	return s.IdentifyCredentialShrink
}

func (s *CreateIdentifyCredentialShrinkRequest) SetIdentifyCredentialShrink(v string) *CreateIdentifyCredentialShrinkRequest {
	s.IdentifyCredentialShrink = &v
	return s
}

func (s *CreateIdentifyCredentialShrinkRequest) Validate() error {
	return dara.Validate(s)
}

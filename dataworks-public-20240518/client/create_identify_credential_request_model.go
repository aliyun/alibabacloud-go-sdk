// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateIdentifyCredentialRequest interface {
	dara.Model
	String() string
	GoString() string
	SetIdentifyCredential(v *IdentifyCredential) *CreateIdentifyCredentialRequest
	GetIdentifyCredential() *IdentifyCredential
}

type CreateIdentifyCredentialRequest struct {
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
	IdentifyCredential *IdentifyCredential `json:"IdentifyCredential,omitempty" xml:"IdentifyCredential,omitempty"`
}

func (s CreateIdentifyCredentialRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateIdentifyCredentialRequest) GoString() string {
	return s.String()
}

func (s *CreateIdentifyCredentialRequest) GetIdentifyCredential() *IdentifyCredential {
	return s.IdentifyCredential
}

func (s *CreateIdentifyCredentialRequest) SetIdentifyCredential(v *IdentifyCredential) *CreateIdentifyCredentialRequest {
	s.IdentifyCredential = v
	return s
}

func (s *CreateIdentifyCredentialRequest) Validate() error {
	if s.IdentifyCredential != nil {
		if err := s.IdentifyCredential.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCloudAccountRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *UpdateCloudAccountRequest
	GetClientToken() *string
	SetCloudAccountId(v string) *UpdateCloudAccountRequest
	GetCloudAccountId() *string
	SetCloudAccountName(v string) *UpdateCloudAccountRequest
	GetCloudAccountName() *string
	SetCloudAccountOwner(v *UpdateCloudAccountRequestCloudAccountOwner) *UpdateCloudAccountRequest
	GetCloudAccountOwner() *UpdateCloudAccountRequestCloudAccountOwner
	SetInstanceId(v string) *UpdateCloudAccountRequest
	GetInstanceId() *string
}

type UpdateCloudAccountRequest struct {
	// Ensures the idempotence of the request. You can generate a parameter value from your client to ensure that the parameter value is unique among different requests. The ClientToken can contain only ASCII characters and cannot exceed 64 characters in length. For more information, see References: [How to ensure idempotence](https://www.alibabacloud.com/help/zh/ecs/developer-reference/how-to-ensure-idempotence).
	//
	// This parameter is required.
	//
	// example:
	//
	// client-token-example
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The cloud account ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// ca_01kmegjc11qa1txxxxx
	CloudAccountId *string `json:"CloudAccountId,omitempty" xml:"CloudAccountId,omitempty"`
	// The cloud account name.
	//
	// example:
	//
	// cloud_account_xxx
	CloudAccountName *string `json:"CloudAccountName,omitempty" xml:"CloudAccountName,omitempty"`
	// The cloud account approval owner.
	CloudAccountOwner *UpdateCloudAccountRequestCloudAccountOwner `json:"CloudAccountOwner,omitempty" xml:"CloudAccountOwner,omitempty" type:"Struct"`
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// idaas_ue2jvisn35ea5lmthk267xxxxx
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
}

func (s UpdateCloudAccountRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateCloudAccountRequest) GoString() string {
	return s.String()
}

func (s *UpdateCloudAccountRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *UpdateCloudAccountRequest) GetCloudAccountId() *string {
	return s.CloudAccountId
}

func (s *UpdateCloudAccountRequest) GetCloudAccountName() *string {
	return s.CloudAccountName
}

func (s *UpdateCloudAccountRequest) GetCloudAccountOwner() *UpdateCloudAccountRequestCloudAccountOwner {
	return s.CloudAccountOwner
}

func (s *UpdateCloudAccountRequest) GetInstanceId() *string {
	return s.InstanceId
}

func (s *UpdateCloudAccountRequest) SetClientToken(v string) *UpdateCloudAccountRequest {
	s.ClientToken = &v
	return s
}

func (s *UpdateCloudAccountRequest) SetCloudAccountId(v string) *UpdateCloudAccountRequest {
	s.CloudAccountId = &v
	return s
}

func (s *UpdateCloudAccountRequest) SetCloudAccountName(v string) *UpdateCloudAccountRequest {
	s.CloudAccountName = &v
	return s
}

func (s *UpdateCloudAccountRequest) SetCloudAccountOwner(v *UpdateCloudAccountRequestCloudAccountOwner) *UpdateCloudAccountRequest {
	s.CloudAccountOwner = v
	return s
}

func (s *UpdateCloudAccountRequest) SetInstanceId(v string) *UpdateCloudAccountRequest {
	s.InstanceId = &v
	return s
}

func (s *UpdateCloudAccountRequest) Validate() error {
	if s.CloudAccountOwner != nil {
		if err := s.CloudAccountOwner.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateCloudAccountRequestCloudAccountOwner struct {
	// The list of owner user IDs.
	UserIds []*string `json:"UserIds,omitempty" xml:"UserIds,omitempty" type:"Repeated"`
}

func (s UpdateCloudAccountRequestCloudAccountOwner) String() string {
	return dara.Prettify(s)
}

func (s UpdateCloudAccountRequestCloudAccountOwner) GoString() string {
	return s.String()
}

func (s *UpdateCloudAccountRequestCloudAccountOwner) GetUserIds() []*string {
	return s.UserIds
}

func (s *UpdateCloudAccountRequestCloudAccountOwner) SetUserIds(v []*string) *UpdateCloudAccountRequestCloudAccountOwner {
	s.UserIds = v
	return s
}

func (s *UpdateCloudAccountRequestCloudAccountOwner) Validate() error {
	return dara.Validate(s)
}

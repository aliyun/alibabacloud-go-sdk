// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWorkspaceCrossAccountAcrConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *CreateWorkspaceCrossAccountAcrConfigRequestBody) *CreateWorkspaceCrossAccountAcrConfigRequest
	GetBody() *CreateWorkspaceCrossAccountAcrConfigRequestBody
}

type CreateWorkspaceCrossAccountAcrConfigRequest struct {
	// Specifies the ACR Enterprise instance ID and RAM pull role ARN of the account that owns the image for shared use in the current workspace.
	//
	// This parameter is required.
	Body *CreateWorkspaceCrossAccountAcrConfigRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
}

func (s CreateWorkspaceCrossAccountAcrConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkspaceCrossAccountAcrConfigRequest) GoString() string {
	return s.String()
}

func (s *CreateWorkspaceCrossAccountAcrConfigRequest) GetBody() *CreateWorkspaceCrossAccountAcrConfigRequestBody {
	return s.Body
}

func (s *CreateWorkspaceCrossAccountAcrConfigRequest) SetBody(v *CreateWorkspaceCrossAccountAcrConfigRequestBody) *CreateWorkspaceCrossAccountAcrConfigRequest {
	s.Body = v
	return s
}

func (s *CreateWorkspaceCrossAccountAcrConfigRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateWorkspaceCrossAccountAcrConfigRequestBody struct {
	// The ACR Enterprise instance ID of the account that owns the image. The instance must be in the same region as the current workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// cri-example
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The RAM pull role ARN of the account that owns the image. The role must trust agentcore.aliyuncs.com and have permissions to query the instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// acs:ram::1234567890123456:role/acr-pull
	PullRoleArn *string `json:"pullRoleArn,omitempty" xml:"pullRoleArn,omitempty"`
}

func (s CreateWorkspaceCrossAccountAcrConfigRequestBody) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkspaceCrossAccountAcrConfigRequestBody) GoString() string {
	return s.String()
}

func (s *CreateWorkspaceCrossAccountAcrConfigRequestBody) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateWorkspaceCrossAccountAcrConfigRequestBody) GetPullRoleArn() *string {
	return s.PullRoleArn
}

func (s *CreateWorkspaceCrossAccountAcrConfigRequestBody) SetInstanceId(v string) *CreateWorkspaceCrossAccountAcrConfigRequestBody {
	s.InstanceId = &v
	return s
}

func (s *CreateWorkspaceCrossAccountAcrConfigRequestBody) SetPullRoleArn(v string) *CreateWorkspaceCrossAccountAcrConfigRequestBody {
	s.PullRoleArn = &v
	return s
}

func (s *CreateWorkspaceCrossAccountAcrConfigRequestBody) Validate() error {
	return dara.Validate(s)
}

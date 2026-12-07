// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateWorkspaceCrossAccountAcrConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *UpdateWorkspaceCrossAccountAcrConfigRequestBody) *UpdateWorkspaceCrossAccountAcrConfigRequest
	GetBody() *UpdateWorkspaceCrossAccountAcrConfigRequestBody
}

type UpdateWorkspaceCrossAccountAcrConfigRequest struct {
	// Specifies the new RAM pull role ARN and the impactToken obtained when the user confirms the list of associated agents. This credential is required even if the list is empty.
	//
	// This parameter is required.
	Body *UpdateWorkspaceCrossAccountAcrConfigRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
}

func (s UpdateWorkspaceCrossAccountAcrConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateWorkspaceCrossAccountAcrConfigRequest) GoString() string {
	return s.String()
}

func (s *UpdateWorkspaceCrossAccountAcrConfigRequest) GetBody() *UpdateWorkspaceCrossAccountAcrConfigRequestBody {
	return s.Body
}

func (s *UpdateWorkspaceCrossAccountAcrConfigRequest) SetBody(v *UpdateWorkspaceCrossAccountAcrConfigRequestBody) *UpdateWorkspaceCrossAccountAcrConfigRequest {
	s.Body = v
	return s
}

func (s *UpdateWorkspaceCrossAccountAcrConfigRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateWorkspaceCrossAccountAcrConfigRequestBody struct {
	// The original credential obtained from the associated agent list upon user confirmation. This parameter is required even if the number of associated agents is zero.
	//
	// This parameter is required.
	//
	// example:
	//
	// opaque-confirmation
	ImpactToken *string `json:"impactToken,omitempty" xml:"impactToken,omitempty"`
	// The RAM pull role ARN of the account that owns the image. The role must trust agentcore.aliyuncs.com and have permissions to query the instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// acs:ram::1234567890123456:role/acr-pull
	PullRoleArn *string `json:"pullRoleArn,omitempty" xml:"pullRoleArn,omitempty"`
}

func (s UpdateWorkspaceCrossAccountAcrConfigRequestBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateWorkspaceCrossAccountAcrConfigRequestBody) GoString() string {
	return s.String()
}

func (s *UpdateWorkspaceCrossAccountAcrConfigRequestBody) GetImpactToken() *string {
	return s.ImpactToken
}

func (s *UpdateWorkspaceCrossAccountAcrConfigRequestBody) GetPullRoleArn() *string {
	return s.PullRoleArn
}

func (s *UpdateWorkspaceCrossAccountAcrConfigRequestBody) SetImpactToken(v string) *UpdateWorkspaceCrossAccountAcrConfigRequestBody {
	s.ImpactToken = &v
	return s
}

func (s *UpdateWorkspaceCrossAccountAcrConfigRequestBody) SetPullRoleArn(v string) *UpdateWorkspaceCrossAccountAcrConfigRequestBody {
	s.PullRoleArn = &v
	return s
}

func (s *UpdateWorkspaceCrossAccountAcrConfigRequestBody) Validate() error {
	return dara.Validate(s)
}

// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateWorkspaceCrossAccountAcrConfigResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *UpdateWorkspaceCrossAccountAcrConfigResponseBody
	GetCode() *string
	SetData(v *UpdateWorkspaceCrossAccountAcrConfigResponseBodyData) *UpdateWorkspaceCrossAccountAcrConfigResponseBody
	GetData() *UpdateWorkspaceCrossAccountAcrConfigResponseBodyData
	SetHttpStatusCode(v int32) *UpdateWorkspaceCrossAccountAcrConfigResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *UpdateWorkspaceCrossAccountAcrConfigResponseBody
	GetMessage() *string
	SetRequestId(v string) *UpdateWorkspaceCrossAccountAcrConfigResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdateWorkspaceCrossAccountAcrConfigResponseBody
	GetSuccess() *bool
}

type UpdateWorkspaceCrossAccountAcrConfigResponseBody struct {
	// The business status code.
	//
	// This parameter is required.
	//
	// example:
	//
	// SUCCESS
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The saved cross-account ACR configuration for the workspace.
	//
	// This parameter is required.
	Data *UpdateWorkspaceCrossAccountAcrConfigResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code.
	//
	// This parameter is required.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The response message.
	//
	// This parameter is required.
	//
	// example:
	//
	// success
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 12345678-1234-1234-1234-123456789012
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// This parameter is required.
	//
	// example:
	//
	// true
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s UpdateWorkspaceCrossAccountAcrConfigResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateWorkspaceCrossAccountAcrConfigResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponseBody) GetCode() *string {
	return s.Code
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponseBody) GetData() *UpdateWorkspaceCrossAccountAcrConfigResponseBodyData {
	return s.Data
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponseBody) GetMessage() *string {
	return s.Message
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponseBody) SetCode(v string) *UpdateWorkspaceCrossAccountAcrConfigResponseBody {
	s.Code = &v
	return s
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponseBody) SetData(v *UpdateWorkspaceCrossAccountAcrConfigResponseBodyData) *UpdateWorkspaceCrossAccountAcrConfigResponseBody {
	s.Data = v
	return s
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponseBody) SetHttpStatusCode(v int32) *UpdateWorkspaceCrossAccountAcrConfigResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponseBody) SetMessage(v string) *UpdateWorkspaceCrossAccountAcrConfigResponseBody {
	s.Message = &v
	return s
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponseBody) SetRequestId(v string) *UpdateWorkspaceCrossAccountAcrConfigResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponseBody) SetSuccess(v bool) *UpdateWorkspaceCrossAccountAcrConfigResponseBody {
	s.Success = &v
	return s
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateWorkspaceCrossAccountAcrConfigResponseBodyData struct {
	// The ACR Enterprise instance ID of the account that owns the image. The instance is in the same region as the current workspace.
	//
	// This parameter is required.
	//
	// example:
	//
	// cri-example
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The ACR instance name.
	//
	// This parameter is required.
	//
	// example:
	//
	// Production image instance
	InstanceName *string `json:"instanceName,omitempty" xml:"instanceName,omitempty"`
	// The RAM pull role ARN of the account that owns the image. The role must trust agentcore.aliyuncs.com and have permissions to query the instance.
	//
	// This parameter is required.
	//
	// example:
	//
	// acs:ram::1234567890123456:role/acr-pull
	PullRoleArn *string `json:"pullRoleArn,omitempty" xml:"pullRoleArn,omitempty"`
	// The number of agents in the current workspace that use this instance in at least one running version. The count is deduplicated by agentId and includes agents with direct pulls and cache enabled.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2
	RelatedAgentCount *int64 `json:"relatedAgentCount,omitempty" xml:"relatedAgentCount,omitempty"`
}

func (s UpdateWorkspaceCrossAccountAcrConfigResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateWorkspaceCrossAccountAcrConfigResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponseBodyData) GetInstanceId() *string {
	return s.InstanceId
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponseBodyData) GetInstanceName() *string {
	return s.InstanceName
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponseBodyData) GetPullRoleArn() *string {
	return s.PullRoleArn
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponseBodyData) GetRelatedAgentCount() *int64 {
	return s.RelatedAgentCount
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponseBodyData) SetInstanceId(v string) *UpdateWorkspaceCrossAccountAcrConfigResponseBodyData {
	s.InstanceId = &v
	return s
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponseBodyData) SetInstanceName(v string) *UpdateWorkspaceCrossAccountAcrConfigResponseBodyData {
	s.InstanceName = &v
	return s
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponseBodyData) SetPullRoleArn(v string) *UpdateWorkspaceCrossAccountAcrConfigResponseBodyData {
	s.PullRoleArn = &v
	return s
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponseBodyData) SetRelatedAgentCount(v int64) *UpdateWorkspaceCrossAccountAcrConfigResponseBodyData {
	s.RelatedAgentCount = &v
	return s
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponseBodyData) Validate() error {
	return dara.Validate(s)
}

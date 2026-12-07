// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWorkspaceCrossAccountAcrConfigResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *CreateWorkspaceCrossAccountAcrConfigResponseBody
	GetCode() *string
	SetData(v *CreateWorkspaceCrossAccountAcrConfigResponseBodyData) *CreateWorkspaceCrossAccountAcrConfigResponseBody
	GetData() *CreateWorkspaceCrossAccountAcrConfigResponseBodyData
	SetHttpStatusCode(v int32) *CreateWorkspaceCrossAccountAcrConfigResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *CreateWorkspaceCrossAccountAcrConfigResponseBody
	GetMessage() *string
	SetRequestId(v string) *CreateWorkspaceCrossAccountAcrConfigResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *CreateWorkspaceCrossAccountAcrConfigResponseBody
	GetSuccess() *bool
}

type CreateWorkspaceCrossAccountAcrConfigResponseBody struct {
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
	Data *CreateWorkspaceCrossAccountAcrConfigResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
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

func (s CreateWorkspaceCrossAccountAcrConfigResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkspaceCrossAccountAcrConfigResponseBody) GoString() string {
	return s.String()
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponseBody) GetCode() *string {
	return s.Code
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponseBody) GetData() *CreateWorkspaceCrossAccountAcrConfigResponseBodyData {
	return s.Data
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponseBody) GetMessage() *string {
	return s.Message
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponseBody) SetCode(v string) *CreateWorkspaceCrossAccountAcrConfigResponseBody {
	s.Code = &v
	return s
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponseBody) SetData(v *CreateWorkspaceCrossAccountAcrConfigResponseBodyData) *CreateWorkspaceCrossAccountAcrConfigResponseBody {
	s.Data = v
	return s
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponseBody) SetHttpStatusCode(v int32) *CreateWorkspaceCrossAccountAcrConfigResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponseBody) SetMessage(v string) *CreateWorkspaceCrossAccountAcrConfigResponseBody {
	s.Message = &v
	return s
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponseBody) SetRequestId(v string) *CreateWorkspaceCrossAccountAcrConfigResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponseBody) SetSuccess(v bool) *CreateWorkspaceCrossAccountAcrConfigResponseBody {
	s.Success = &v
	return s
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateWorkspaceCrossAccountAcrConfigResponseBodyData struct {
	// The ACR Enterprise instance ID of the account that owns the image. The instance must be in the same region as the current workspace.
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
	// The number of agents that use this instance and have at least one running version in the current workspace. The count is deduplicated by agentId and includes agents that pull images directly and agents that have caching enabled.
	//
	// This parameter is required.
	//
	// example:
	//
	// 2
	RelatedAgentCount *int64 `json:"relatedAgentCount,omitempty" xml:"relatedAgentCount,omitempty"`
}

func (s CreateWorkspaceCrossAccountAcrConfigResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkspaceCrossAccountAcrConfigResponseBodyData) GoString() string {
	return s.String()
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponseBodyData) GetInstanceId() *string {
	return s.InstanceId
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponseBodyData) GetInstanceName() *string {
	return s.InstanceName
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponseBodyData) GetPullRoleArn() *string {
	return s.PullRoleArn
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponseBodyData) GetRelatedAgentCount() *int64 {
	return s.RelatedAgentCount
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponseBodyData) SetInstanceId(v string) *CreateWorkspaceCrossAccountAcrConfigResponseBodyData {
	s.InstanceId = &v
	return s
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponseBodyData) SetInstanceName(v string) *CreateWorkspaceCrossAccountAcrConfigResponseBodyData {
	s.InstanceName = &v
	return s
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponseBodyData) SetPullRoleArn(v string) *CreateWorkspaceCrossAccountAcrConfigResponseBodyData {
	s.PullRoleArn = &v
	return s
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponseBodyData) SetRelatedAgentCount(v int64) *CreateWorkspaceCrossAccountAcrConfigResponseBodyData {
	s.RelatedAgentCount = &v
	return s
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponseBodyData) Validate() error {
	return dara.Validate(s)
}
